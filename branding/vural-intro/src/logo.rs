use std::{f64::consts::TAU, time::Duration};

use crate::{Cell, Color, Corner, CornerFormat, Frame, INTRO_DURATION, Size, Theme};

const MIN_WIDTH: usize = 40;
const MIN_HEIGHT: usize = 14;
const MARK_HEIGHT: usize = 19;
const MIN_MARK_HEIGHT: usize = 11;
const TURN_PERIOD: Duration = Duration::from_secs(8);
const TURN_DURATION: Duration = Duration::from_millis(2200);

#[derive(Clone, Copy, PartialEq, Eq)]
enum Format {
    Braille,
    Ascii,
}

impl Format {
    fn horizontal_dots(self) -> usize {
        match self {
            Self::Braille => 2,
            Self::Ascii => 1,
        }
    }
}

type Point = (f64, f64);

pub struct Logo {
    arms: [Path; 2],
    outline: [Path; 2],
}

impl Default for Logo {
    fn default() -> Self {
        Self::new()
    }
}

impl Logo {
    pub fn new() -> Self {
        let tip = (0.0, 0.54);
        Self {
            arms: [
                Path::new(curve([
                    (-0.41, -0.31),
                    (-0.38, -0.55),
                    (-0.67, -0.60),
                    (-0.60, -0.31),
                    (-0.51, -0.02),
                    (-0.23, 0.25),
                    tip,
                ])),
                Path::new(curve([
                    (0.64, -0.48),
                    (0.63, -0.11),
                    (0.25, -0.27),
                    (0.22, 0.02),
                    (0.20, 0.21),
                    (0.12, 0.40),
                    tip,
                ])),
            ],
            outline: [Path::new(decagon_half(1.0)), Path::new(decagon_half(-1.0))],
        }
    }

    /// Render the opening. With no landing target, the logo stays centered.
    ///
    /// Returns no frame after the opening ends or when the viewport is too small.
    pub fn intro_frame(
        &self,
        viewport: Size,
        elapsed: Duration,
        theme: Theme,
        landing: Option<Corner>,
    ) -> Option<Frame> {
        let width = usize::from(viewport.columns);
        let height = usize::from(viewport.rows);
        if elapsed >= INTRO_DURATION || width < MIN_WIDTH || height < MIN_HEIGHT {
            return None;
        }

        let phase = elapsed.as_secs_f64();
        let pixel_height = (height * 2) as f64;
        let mut center = ((width as f64 - 1.0) / 2.0, (pixel_height - 1.0) / 2.0);
        let mut scale = ((width as f64 - 4.0) / 2.0).min(pixel_height * 0.44);
        if let Some(mut corner) = landing {
            corner.area.columns = corner.area.columns.min(viewport.columns);
            corner.area.rows = corner.area.rows.min(viewport.rows);
            if let Some((mark_width, mark_height, mark_scale)) = mark_dimensions(corner.area) {
                if phase >= 1.23 {
                    return self.corner_frame(corner, Duration::ZERO, theme);
                }
                let travel = smooth((phase - 1.02) / 0.21);
                let target = mark_center(mark_width, mark_height);
                center = (
                    lerp(center.0, target.0, travel),
                    lerp(center.1, target.1, travel),
                );
                scale = lerp(scale.max(mark_scale), mark_scale, travel);
            }
        }
        let placement = Placement::new(center, scale, 0.0);
        let mut canvas = Canvas::new(width, height, Format::Ascii);
        self.draw(
            &mut canvas,
            placement,
            phase / 0.47,
            (phase - 0.47) / 0.38,
            0.0,
        );
        Some(canvas.into_frame(theme))
    }

    fn draw(
        &self,
        canvas: &mut Canvas,
        placement: Placement,
        arm_progress: f64,
        outline_progress: f64,
        outline_gain: f64,
    ) {
        for arm in &self.arms {
            arm.draw(
                canvas,
                arm_progress,
                placement,
                canvas.arm_radius(placement.scale),
                Part::Mark,
            );
        }
        for side in &self.outline {
            side.draw(
                canvas,
                outline_progress,
                placement,
                (placement.scale * 0.022).max(canvas.outline_radius()) + outline_gain,
                Part::Outline,
            );
        }
    }

    /// Render only the mark. Measure elapsed time from when it was first shown.
    ///
    /// The frame fits inside the reserved area, or returns no frame at small sizes.
    pub fn corner_frame(&self, corner: Corner, elapsed: Duration, theme: Theme) -> Option<Frame> {
        let (mark_width, mark_height, mark_scale) = mark_dimensions(corner.area)?;
        let format = match corner.format {
            CornerFormat::Braille => Format::Braille,
            CornerFormat::Ascii => Format::Ascii,
        };
        let angle = if corner.animate && corner_is_turning(elapsed) {
            let seconds = elapsed.as_secs_f64() % TURN_PERIOD.as_secs_f64();
            TAU * smooth(seconds / TURN_DURATION.as_secs_f64())
        } else {
            0.0
        };
        let mut canvas = Canvas::new(mark_width, mark_height, format);
        let factor = format.horizontal_dots() as f64;
        let (x, y) = mark_center(mark_width, mark_height);
        let placement = Placement::new(
            ((x + 0.5) * factor - 0.5, (y + 0.5) * factor - 0.5),
            mark_scale * factor,
            angle,
        );
        let outline_gain = if mark_height == MARK_HEIGHT && format == Format::Braille {
            0.07
        } else {
            0.0
        };
        self.draw(&mut canvas, placement, 1.0, 1.0, outline_gain);
        Some(canvas.into_frame(theme))
    }
}

/// Whether an animated mark is currently turning.
pub fn corner_is_turning(elapsed: Duration) -> bool {
    elapsed >= TURN_PERIOD && elapsed.as_nanos() % TURN_PERIOD.as_nanos() < TURN_DURATION.as_nanos()
}

fn mark_dimensions(area: Size) -> Option<(usize, usize, f64)> {
    let rows = MARK_HEIGHT
        .min(usize::from(area.rows))
        .min(usize::from(area.columns).div_ceil(2));
    (rows >= MIN_MARK_HEIGHT).then(|| (2 * rows - 1, rows, rows as f64 - 1.5))
}

fn mark_center(width: usize, height: usize) -> Point {
    ((width - 1) as f64 / 2.0, height as f64 - 0.5)
}

#[derive(Clone, Copy)]
struct Placement {
    center: Point,
    scale: f64,
    sin: f64,
    cos: f64,
}

impl Placement {
    fn new(center: Point, scale: f64, angle: f64) -> Self {
        let (sin, cos) = angle.sin_cos();
        Self {
            center,
            scale,
            sin,
            cos,
        }
    }

    fn project(self, x: f64, y: f64) -> (Point, f64, f64) {
        // In a left turn, the left edge moves toward the viewer first.
        let depth = -x * self.sin;
        let perspective = 1.0 / (1.0 - depth * 0.21);
        let point = (
            self.center.0 + x * self.cos * perspective * self.scale,
            self.center.1 + y * perspective * self.scale,
        );
        let lighting = (0.86 - 0.13 * x - 0.14 * y + 0.16 * depth).clamp(0.46, 1.0);
        (point, perspective, lighting)
    }
}

#[derive(Clone, Copy, Default)]
enum Part {
    #[default]
    Mark,
    Outline,
}

impl Part {
    fn strength(self) -> f64 {
        match self {
            Self::Mark => 1.0,
            Self::Outline => 0.44,
        }
    }

    fn color(self, theme: Theme) -> Color {
        match self {
            Self::Mark => theme.mark,
            Self::Outline => theme.outline,
        }
    }
}

#[derive(Clone, Copy, Default)]
struct Pixel {
    light: u8,
    part: Part,
}

struct Path {
    points: Vec<Point>,
    segment_lengths: Vec<f64>,
    length: f64,
}

impl Path {
    fn new(points: Vec<Point>) -> Self {
        let segment_lengths: Vec<_> = points
            .windows(2)
            .map(|pair| (pair[1].0 - pair[0].0).hypot(pair[1].1 - pair[0].1))
            .collect();
        let length = segment_lengths.iter().sum();
        Self {
            points,
            segment_lengths,
            length,
        }
    }

    fn draw(
        &self,
        canvas: &mut Canvas,
        progress: f64,
        placement: Placement,
        radius: f64,
        part: Part,
    ) {
        let mut remaining = self.length * progress.clamp(0.0, 1.0);
        for (pair, &length) in self.points.windows(2).zip(&self.segment_lengths) {
            if remaining <= 0.0 {
                break;
            }
            let visible = length.min(remaining);
            let steps = (visible * placement.scale * 2.0).ceil().max(1.0) as usize;
            for step in 0..=steps {
                let t = (visible / length) * (step as f64 / steps as f64);
                let x = lerp(pair[0].0, pair[1].0, t);
                let y = lerp(pair[0].1, pair[1].1, t);
                let (point, perspective, lighting) = placement.project(x, y);
                canvas.dot(point, (radius * perspective).max(0.61), lighting, part);
            }
            remaining -= visible;
        }
    }
}

struct Canvas {
    width: usize,
    height: usize,
    pixels: Vec<Pixel>,
    format: Format,
}

impl Canvas {
    fn new(cols: usize, rows: usize, format: Format) -> Self {
        // A typical terminal cell is twice as tall as it is wide.
        let width = cols * format.horizontal_dots();
        let height = rows * format.horizontal_dots() * 2;
        Self {
            width,
            height,
            pixels: vec![Pixel::default(); width * height],
            format,
        }
    }

    fn outline_radius(&self) -> f64 {
        if self.format == Format::Braille {
            0.84
        } else {
            0.61
        }
    }

    fn arm_radius(&self, scale: f64) -> f64 {
        let width = if self.format == Format::Braille {
            0.083
        } else {
            0.075
        };
        (scale * width).max(1.0)
    }

    fn dot(&mut self, (x, y): Point, radius: f64, brightness: f64, part: Part) {
        let left = (x - radius).ceil() as usize;
        let right = ((x + radius).floor() as usize + 1).min(self.width);
        let top = (y - radius).ceil() as usize;
        let bottom = ((y + radius).floor() as usize + 1).min(self.height);
        for row in top..bottom {
            for col in left..right {
                let squared_distance = (col as f64 - x).powi(2) + (row as f64 - y).powi(2);
                if squared_distance <= radius * radius {
                    let coverage = (radius + 0.32 - squared_distance.sqrt()).min(1.0);
                    let light = (part.strength() * brightness * coverage * 255.0).round() as u8;
                    let pixel = &mut self.pixels[row * self.width + col];
                    if light > pixel.light {
                        *pixel = Pixel { light, part };
                    }
                }
            }
        }
    }

    fn into_frame(self, theme: Theme) -> Frame {
        if self.format == Format::Braille {
            return self.braille_frame(theme);
        }
        self.pixels
            .chunks_exact(self.width * 2)
            .map(|pair| {
                let (upper, lower) = pair.split_at(self.width);
                upper
                    .iter()
                    .zip(lower)
                    .map(|(&top, &bottom)| {
                        const SHADES: &[u8] = b" .:-=+*#%@";
                        let light = usize::from(top.light) + usize::from(bottom.light);
                        let level = (light * (SHADES.len() - 1)).div_ceil(510);
                        let brightest = if top.light >= bottom.light {
                            top
                        } else {
                            bottom
                        };
                        Cell {
                            glyph: char::from(SHADES[level]),
                            foreground: brightest.part.color(theme),
                            dim: false,
                        }
                    })
                    .collect()
            })
            .collect()
    }

    fn braille_frame(&self, theme: Theme) -> Frame {
        // Braille numbers dots down each column, with dots 7 and 8 on the last row.
        const DOTS: [[u32; 2]; 4] = [[1, 8], [2, 16], [4, 32], [64, 128]];
        self.pixels
            .chunks_exact(self.width * 4)
            .map(|band| {
                let mut line = Vec::with_capacity(self.width / 2);
                for x in (0..self.width).step_by(2) {
                    let mut mask = 0;
                    let mut peak = Pixel::default();
                    for (y, dots) in DOTS.iter().enumerate() {
                        for (dx, bit) in dots.iter().enumerate() {
                            let pixel = band[y * self.width + x + dx];
                            if pixel.light != 0 {
                                mask |= bit;
                                if pixel.light > peak.light {
                                    peak = pixel;
                                }
                            }
                        }
                    }
                    line.push(Cell {
                        glyph: if mask == 0 {
                            ' '
                        } else {
                            char::from_u32(0x2800 + mask).unwrap()
                        },
                        foreground: peak.part.color(theme),
                        dim: mask != 0 && theme.dim_braille && peak.light < 108,
                    });
                }
                line
            })
            .collect()
    }
}

fn curve(points: [Point; 7]) -> Vec<Point> {
    let mut samples = vec![points[0]];
    for segment in points.windows(4).step_by(3) {
        for step in 1..=40 {
            let t = step as f64 / 40.0;
            let u = 1.0 - t;
            let weights = [u.powi(3), 3.0 * u * u * t, 3.0 * u * t * t, t.powi(3)];
            let point = segment
                .iter()
                .zip(weights)
                .fold((0.0, 0.0), |(x, y), (&(px, py), weight)| {
                    (x + px * weight, y + py * weight)
                });
            samples.push(point);
        }
    }
    samples
}

fn decagon_half(direction: f64) -> Vec<Point> {
    (0..=5)
        .map(|index| {
            let angle = direction * index as f64 * TAU / 10.0;
            (angle.sin(), -angle.cos())
        })
        .collect()
}

fn lerp(start: f64, end: f64, t: f64) -> f64 {
    start + (end - start) * t
}

fn smooth(t: f64) -> f64 {
    let t = t.clamp(0.0, 1.0);
    t * t * (3.0 - 2.0 * t)
}
