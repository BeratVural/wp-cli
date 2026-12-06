//! Terminal-independent frames for the Vural opening and optional corner mark.

mod logo;
pub use logo::{Logo, corner_is_turning};
use std::time::Duration;

/// The opening ends after this duration.
pub const INTRO_DURATION: Duration = Duration::from_millis(1300);

/// A rectangle measured in terminal cells.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Size {
    pub columns: u16,
    pub rows: u16,
}

/// A foreground color for the host renderer.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum Color {
    #[default]
    Default,
    Indexed(u8),
    Rgb(u8, u8, u8),
}

/// The default palette inherits the terminal foreground.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Theme {
    pub mark: Color,
    pub outline: Color,
    pub dim_braille: bool,
}

impl Default for Theme {
    fn default() -> Self {
        Self {
            mark: Color::Default,
            outline: Color::Default,
            dim_braille: true,
        }
    }
}

/// A terminal cell. A space can be used as transparency by the host.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Cell {
    pub glyph: char,
    pub foreground: Color,
    pub dim: bool,
}

/// Rows of cells, starting at the top-left of the supplied area.
pub type Frame = Vec<Vec<Cell>>;

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum CornerFormat {
    #[default]
    Braille,
    Ascii,
}

/// The area the host has reserved for the corner mark.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Corner {
    pub area: Size,
    pub format: CornerFormat,
    pub animate: bool,
}
