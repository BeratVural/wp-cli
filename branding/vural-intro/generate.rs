// Uses the original terminal-independent Vural renderer without modifications.
use std::io::{self, Write};
use std::time::Duration;
use vural_intro::{Color, Logo, Size, Theme};
fn main() -> io::Result<()> {
    let mut out = io::BufWriter::new(io::stdout().lock());
    out.write_all(b"VURAL1")?;
    let logo = Logo::new();
    let theme = Theme { mark: Color::Indexed(1), outline: Color::Indexed(2), ..Theme::default() };
    let sizes = [(40u16,14u16),(60,20),(80,24),(120,32)];
    out.write_all(&[sizes.len() as u8])?;
    for (columns, rows) in sizes {
        out.write_all(&columns.to_le_bytes())?;
        out.write_all(&rows.to_le_bytes())?;
        out.write_all(&52u16.to_le_bytes())?;
        for step in 0..52 {
            let frame = logo.intro_frame(Size { columns, rows }, Duration::from_millis(step*25), theme, None).unwrap();
            for row in frame { for cell in row {
                assert!(cell.glyph.is_ascii() && !cell.glyph.is_ascii_control());
                let style = match cell.foreground { Color::Indexed(1) => 1, Color::Indexed(2) => 2, _ => 0 };
                out.write_all(&[cell.glyph as u8, style])?;
            }}
        }
    }
    out.flush()
}
