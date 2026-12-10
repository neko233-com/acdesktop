use std::sync::atomic::{AtomicU64, Ordering};

use acdesktop_core::{AppError, CommandContext, DeliverySemantics, PlatformAdapter};

use crate::cli::Commands;

static NEXT_OWNER: AtomicU64 = AtomicU64::new(1);

pub(super) struct IndicatorGuard<'a> {
    adapter: &'a dyn PlatformAdapter,
    transient_owner: Option<String>,
}

#[cfg(test)]
#[path = "control_indicator_tests.rs"]
mod tests;

impl Drop for IndicatorGuard<'_> {
    fn drop(&mut self) {
        if let Some(owner) = &self.transient_owner {
            let _ = self.adapter.hide_control_indicator(owner);
        }
    }
}

pub(super) fn begin<'a>(
    command: &Commands,
    adapter: &'a dyn PlatformAdapter,
    context: &CommandContext,
) -> Result<Option<IndicatorGuard<'a>>, AppError> {
    if !command.is_mutating()
        || matches!(
            command,
            Commands::Session(_)
                | Commands::CursorOverlay(_)
                | Commands::Batch(_)
                | Commands::Screenshot(_)
        )
    {
        return Ok(None);
    }
    let session = match context.session_id() {
        Some(id) if acdesktop_core::session::read_manifest(id)?.is_some() => Some(id),
        _ => None,
    };
    let transient = session.is_none();
    let owner = session.map(str::to_owned).unwrap_or_else(|| {
        format!(
            "once-{}-{}",
            std::process::id(),
            NEXT_OWNER.fetch_add(1, Ordering::Relaxed)
        )
    });
    let description = context.description().unwrap_or_else(|| command.name());
    if let Err(error) = adapter.show_control_indicator(&owner, !transient, description) {
        if adapter.requires_control_indicator() {
            return Err(error
                .with_disposition(DeliverySemantics::not_delivered())
                .into());
        }
        return Ok(None);
    }
    Ok(Some(IndicatorGuard {
        adapter,
        transient_owner: transient.then_some(owner),
    }))
}
