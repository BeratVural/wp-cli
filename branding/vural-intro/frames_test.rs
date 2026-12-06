use std::time::Duration;
use vural_intro::{
    Color, Corner, CornerFormat, INTRO_DURATION, Logo, Size, Theme, corner_is_turning,
};

const SCREEN: Size = Size {
    columns: 80,
    rows: 24,
};
const CORNER: Corner = Corner {
    area: Size {
        columns: 37,
        rows: 19,
    },
    format: CornerFormat::Braille,
    animate: true,
};

#[test]
fn opening_only_stays_centered_and_ascii() {
    let logo = Logo::new();
    let theme = Theme::default();
    let frame = logo
        .intro_frame(SCREEN, Duration::from_millis(900), theme, None)
        .unwrap();
    assert_eq!(
        Some(&frame),
        logo.intro_frame(SCREEN, Duration::from_millis(1299), theme, None)
            .as_ref()
    );
    assert_eq!(frame.len(), 24);
    assert!(frame.iter().all(|row| row.len() == 80));
    assert!(
        frame
            .iter()
            .flatten()
            .all(|cell| cell.glyph.is_ascii() && !cell.glyph.is_ascii_control())
    );
    assert!(frame.iter().flatten().any(|cell| cell.glyph != ' '));
    assert!(
        logo.intro_frame(SCREEN, INTRO_DURATION, theme, None)
            .is_none()
    );
}

#[test]
fn landing_and_small_viewports_respect_host_layout() {
    let logo = Logo::new();
    let theme = Theme::default();
    let time = Duration::from_millis(1250);
    let landing = logo.intro_frame(SCREEN, time, theme, Some(CORNER)).unwrap();
    assert_eq!(
        landing,
        logo.corner_frame(CORNER, Duration::ZERO, theme).unwrap()
    );
    assert_eq!((landing[0].len(), landing.len()), (37, 19));

    let tiny = Size {
        columns: 20,
        rows: 10,
    };
    let corner = Corner {
        area: tiny,
        ..CORNER
    };
    assert!(logo.corner_frame(corner, Duration::ZERO, theme).is_none());
    assert!(logo.intro_frame(tiny, time, theme, None).is_none());
    assert_eq!(
        logo.intro_frame(SCREEN, time, theme, Some(corner)),
        logo.intro_frame(SCREEN, time, theme, None)
    );

    let tight = Corner {
        area: Size {
            columns: 30,
            rows: 13,
        },
        ..CORNER
    };
    let scaled = logo.corner_frame(tight, Duration::ZERO, theme).unwrap();
    assert_eq!((scaled[0].len(), scaled.len()), (25, 13));
}

#[test]
fn themes_and_ascii_fallback_keep_styling_out_of_text() {
    let logo = Logo::new();
    let theme = Theme {
        mark: Color::Rgb(225, 95, 58),
        outline: Color::Indexed(39),
        dim_braille: true,
    };
    let frame = logo.corner_frame(CORNER, Duration::ZERO, theme).unwrap();
    let cells = || frame.iter().flatten().filter(|cell| cell.glyph != ' ');
    assert!(cells().any(|cell| cell.foreground == theme.mark && !cell.dim));
    assert!(cells().any(|cell| cell.foreground == theme.outline && cell.dim));
    assert!(cells().all(|cell| ('\u{2801}'..='\u{28ff}').contains(&cell.glyph)));

    let ascii = Corner {
        format: CornerFormat::Ascii,
        ..CORNER
    };
    let frame = logo.corner_frame(ascii, Duration::ZERO, theme).unwrap();
    assert!(
        frame
            .iter()
            .flatten()
            .all(|cell| cell.glyph.is_ascii() && !cell.glyph.is_ascii_control() && !cell.dim)
    );
    assert!(
        frame
            .iter()
            .flatten()
            .any(|cell| cell.glyph != ' ' && cell.foreground == theme.outline)
    );

    let flat = Theme {
        dim_braille: false,
        ..theme
    };
    let frame = logo.corner_frame(CORNER, Duration::ZERO, flat).unwrap();
    assert!(frame.iter().flatten().all(|cell| !cell.dim));
}

#[test]
fn turn_timing_and_reduced_motion() {
    let logo = Logo::new();
    let theme = Theme::default();
    let still = Corner {
        animate: false,
        ..CORNER
    };
    let turn = Duration::from_millis(9100);
    let front = logo.corner_frame(CORNER, Duration::ZERO, theme);
    assert!(!corner_is_turning(Duration::from_millis(7999)));
    assert!(corner_is_turning(turn));
    assert_ne!(front, logo.corner_frame(CORNER, turn, theme));
    assert_eq!(front, logo.corner_frame(still, turn, theme));
    assert!(!corner_is_turning(Duration::from_millis(10200)));
    assert_eq!(
        front,
        logo.corner_frame(CORNER, Duration::from_millis(10200), theme)
    );
}
