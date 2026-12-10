use std::time::{Duration, Instant};

use acdesktop_core::{AdapterError, ErrorCode, Rect};

use super::super::{
    display_probe, monitors::OverlayMonitor, raster::Surface, text, window::OverlayWindow,
};

const EDGE: i32 = 24;
const HEIGHT: i32 = 64;

pub(super) struct IndicatorView {
    windows: Vec<OverlayWindow>,
    monitors: Vec<OverlayMonitor>,
    description: String,
    checked: Instant,
}

impl IndicatorView {
    pub(super) fn new() -> Self {
        Self {
            windows: Vec::new(),
            monitors: Vec::new(),
            description: String::new(),
            checked: Instant::now(),
        }
    }

    pub(super) fn present(&mut self, description: &str) -> Result<(), AdapterError> {
        let monitors = display_probe::monitors();
        if !self.windows.is_empty() && description == self.description && monitors == self.monitors
        {
            return Ok(());
        }
        self.description = description.to_owned();
        if !monitors.is_empty() {
            self.monitors = monitors;
        }
        self.draw()
    }

    pub(super) fn refresh(&mut self) -> Result<(), AdapterError> {
        for window in &self.windows {
            window.pump();
            window.raise();
        }
        if self.checked.elapsed() >= Duration::from_secs(1) {
            self.checked = Instant::now();
            let monitors = display_probe::monitors();
            if !monitors.is_empty() && monitors != self.monitors {
                self.monitors = monitors;
                self.draw()?;
            }
        }
        Ok(())
    }

    fn draw(&mut self) -> Result<(), AdapterError> {
        if self.monitors.is_empty() {
            return Err(AdapterError::new(
                ErrorCode::ActionFailed,
                "No display is available for the control indicator",
            ));
        }
        let mut windows = Vec::new();
        let has_primary = self.monitors.iter().any(|monitor| monitor.is_primary);
        for (index, monitor) in self.monitors.iter().enumerate() {
            let bounds = monitor.bounds;
            let x = bounds.x.round() as i32;
            let y = bounds.y.round() as i32;
            let width = bounds.width.round() as i32;
            let height = bounds.height.round() as i32;
            if width <= EDGE * 2 || height <= EDGE * 2 {
                return Err(AdapterError::new(
                    ErrorCode::ActionFailed,
                    "Display is too small for the control indicator",
                ));
            }
            for (x, y, w, h, edge) in [
                (x, y, width, EDGE, 0),
                (x, y + height - EDGE, width, EDGE, 1),
                (x, y + EDGE, EDGE, height - EDGE * 2, 2),
                (x + width - EDGE, y + EDGE, EDGE, height - EDGE * 2, 3),
            ] {
                let surface = edge_surface(w, h, edge)?;
                let window = OverlayWindow::create()?;
                window.present(x, y, w, h, &surface.pixels)?;
                windows.push(window);
            }
            if monitor.is_primary || (!has_primary && index == 0) {
                let width = width.min(640);
                let surface = status_surface(width, &self.description)?;
                let window = OverlayWindow::create()?;
                window.present(
                    x + (bounds.width as i32 - width) / 2,
                    y + EDGE,
                    width,
                    HEIGHT,
                    &surface.pixels,
                )?;
                windows.push(window);
            }
        }
        self.windows = windows;
        Ok(())
    }
}

fn edge_surface(width: i32, height: i32, edge: u8) -> Result<Surface, AdapterError> {
    let mut surface = Surface::try_transparent(width, height)
        .ok_or_else(|| AdapterError::internal("Control indicator surface is too large"))?;
    for y in 0..height {
        for x in 0..width {
            let distance = match edge {
                0 => y,
                1 => height - y - 1,
                2 => x,
                _ => width - x - 1,
            };
            let alpha = ((EDGE - distance).max(0) * 42 / EDGE) as u32;
            let red = alpha * 66 / 255;
            let green = alpha * 153 / 255;
            surface.pixels[(y * width + x) as usize] =
                (alpha << 24) | (red << 16) | (green << 8) | alpha;
        }
    }
    Ok(surface)
}

fn status_surface(width: i32, description: &str) -> Result<Surface, AdapterError> {
    let mut surface = Surface::try_transparent(width, HEIGHT)
        .ok_or_else(|| AdapterError::internal("Control indicator label is too large"))?;
    surface.pixels.fill(0xff171c29);
    let rect = |y| Rect {
        x: 8.0,
        y,
        width: f64::from(width - 16),
        height: 27.0,
    };
    text::draw_label(
        &mut surface,
        &rect(4.0),
        "acdesktop is controlling this computer",
        [0.85, 0.91, 1.0],
        15.0,
    );
    text::draw_label(
        &mut surface,
        &rect(32.0),
        description,
        [1.0, 1.0, 1.0],
        14.0,
    );
    Ok(surface)
}

#[cfg(test)]
#[path = "view_tests.rs"]
mod tests;
