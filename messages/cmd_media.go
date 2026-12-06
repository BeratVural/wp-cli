// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func cmdMedia(sm *SessionManager, client *whatsmeow.Client, name string, params []string) {
	if len(params) == 0 {
		sm.printCommandUsage(name, "<path>")
		return
	}
	sm.mu.RLock()
	chat := sm.currentReceiver
	sm.mu.RUnlock()
	if _, err := validateChat(chat); err != nil {
		sm.uiHandler.PrintError(err)
		return
	}
	if client == nil {
		sm.uiHandler.PrintError(errors.New("not connected"))
		return
	}
	sm.queueNetwork(func() { sendMediaTo(sm, sm.getClient(), name, params, chat) })
}

func sendMediaTo(sm *SessionManager, client *whatsmeow.Client, cmdName string, params []string, receiver string) {
	if checkParam(params, 1) {
		filePath := strings.Join(params, " ")

		jid, err := types.ParseJID(receiver)
		if err != nil {
			sm.uiHandler.PrintError(fmt.Errorf("invalid JID: %v", err))
			return
		}

		if client != nil {
			// S-3: Check file size before reading to prevent OOM
			const maxMediaSize = 100 * 1024 * 1024 // 100 MB
			data, err := readAttachment(filePath, maxMediaSize)
			if err != nil {
				sm.uiHandler.PrintError(err)
				return
			}

			// CQ-4: Auto-detect MIME type from file content and extension
			detectedMIME := detectMIME(filePath, data)

			// Map command to correct media type for upload
			mediaTypes := map[string]whatsmeow.MediaType{
				"sendimage": whatsmeow.MediaImage,
				"sendvideo": whatsmeow.MediaVideo,
				"sendaudio": whatsmeow.MediaAudio,
				"upload":    whatsmeow.MediaDocument,
			}
			mediaType := mediaTypes[cmdName]

			var msg *waProto.Message
			uploaded, err := client.Upload(sm.rootContext(), data, mediaType)
			if err != nil {
				sm.uiHandler.PrintError(fmt.Errorf("failed to upload: %v", err))
				return
			}

			switch cmdName {
			case "sendimage":
				msg = &waProto.Message{
					ImageMessage: &waProto.ImageMessage{
						URL:           proto.String(uploaded.URL),
						DirectPath:    proto.String(uploaded.DirectPath),
						MediaKey:      uploaded.MediaKey,
						Mimetype:      proto.String(detectedMIME),
						FileEncSHA256: uploaded.FileEncSHA256,
						FileSHA256:    uploaded.FileSHA256,
						FileLength:    proto.Uint64(uint64(len(data))),
					},
				}
			case "sendvideo":
				msg = &waProto.Message{
					VideoMessage: &waProto.VideoMessage{
						URL:           proto.String(uploaded.URL),
						DirectPath:    proto.String(uploaded.DirectPath),
						MediaKey:      uploaded.MediaKey,
						Mimetype:      proto.String(detectedMIME),
						FileEncSHA256: uploaded.FileEncSHA256,
						FileSHA256:    uploaded.FileSHA256,
						FileLength:    proto.Uint64(uint64(len(data))),
					},
				}
			case "sendaudio":
				msg = &waProto.Message{
					AudioMessage: &waProto.AudioMessage{
						URL:           proto.String(uploaded.URL),
						DirectPath:    proto.String(uploaded.DirectPath),
						MediaKey:      uploaded.MediaKey,
						Mimetype:      proto.String(detectedMIME),
						FileEncSHA256: uploaded.FileEncSHA256,
						FileSHA256:    uploaded.FileSHA256,
						FileLength:    proto.Uint64(uint64(len(data))),
						PTT:           proto.Bool(true),
					},
				}
			default:
				msg = &waProto.Message{
					DocumentMessage: &waProto.DocumentMessage{
						URL:           proto.String(uploaded.URL),
						DirectPath:    proto.String(uploaded.DirectPath),
						MediaKey:      uploaded.MediaKey,
						Mimetype:      proto.String(detectedMIME),
						FileEncSHA256: uploaded.FileEncSHA256,
						FileSHA256:    uploaded.FileSHA256,
						FileLength:    proto.Uint64(uint64(len(data))),
						FileName:      proto.String(filepath.Base(filePath)),
					},
				}
			}

			resp, err := client.SendMessage(sm.rootContext(), jid, msg)
			if err != nil {
				sm.uiHandler.PrintError(fmt.Errorf("failed to send media: %v", err))
			} else {
				sm.uiHandler.PrintText("Media sent: " + resp.ID)
				sm.storeSentMedia(client, receiver, resp.ID, resp.Timestamp, msg)
			}
		}
	} else {
		sm.printCommandUsage(cmdName, "<filepath>")
	}
}

// detectMIME returns the MIME type for a file, preferring extension-based
// detection and falling back to content sniffing (audit CQ-4).
func detectMIME(path string, data []byte) string {
	// 1. Try extension-based detection
	ext := filepath.Ext(path)
	if ext != "" {
		if mt := mime.TypeByExtension(ext); mt != "" {
			return mt
		}
	}
	// 2. Fall back to content sniffing
	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}

// storeSentMedia persists an outgoing media message (including download
// metadata) and shows it in the open chat, mirroring sendText.
func (sm *SessionManager) storeSentMedia(client *whatsmeow.Client, chatID string, id types.MessageID, ts time.Time, waMsg *waProto.Message) {
	text, _ := extractMessageContent(waMsg)
	if ts.IsZero() {
		ts = time.Now()
	}
	contactID := ""
	if client != nil && client.Store != nil && client.Store.ID != nil {
		contactID = client.Store.ID.String()
	}
	newMsg := Message{
		Id:           id,
		ChatId:       chatID,
		FromMe:       true,
		Delivery:     1,
		Timestamp:    uint64(ts.Unix()),
		Text:         text,
		ContactId:    contactID,
		ContactName:  "Me",
		ContactShort: "Me",
	}
	if err := attachMediaInfo(&newMsg, waMsg); err != nil {
		sm.uiHandler.PrintError(fmt.Errorf("sent media %s: %w", id, err))
	}
	if _, err := sm.db.AddMessage(newMsg); err != nil {
		sm.uiHandler.PrintError(fmt.Errorf("failed to save sent media: %w", err))
		return
	}
	sm.updateSentConversation(newMsg)
	sm.mu.RLock()
	isCurrent := sm.currentReceiver == chatID
	sm.mu.RUnlock()
	if isCurrent {
		sm.uiHandler.NewScreen(sm.getMessages(chatID))
	}
}

// readAttachment validates the opened handle, not an earlier path lookup, and
// bounds allocation even when a file grows while it is being read.
func readAttachment(path string, limit int64) ([]byte, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, errors.New("attachment could not be opened")
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("attachment must be a regular file")
	}
	if info.Size() > limit {
		return nil, errors.New("attachment exceeds the size limit")
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("attachment grew beyond the size limit")
	}
	return data, nil
}
