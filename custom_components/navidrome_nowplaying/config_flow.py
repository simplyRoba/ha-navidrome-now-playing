"""UI-only configuration for Navidrome Now Playing."""

from __future__ import annotations

import secrets
from collections.abc import Mapping
from html import escape
from typing import Any
from urllib.parse import urlsplit
from uuid import uuid4

import voluptuous as vol
from homeassistant.config_entries import ConfigFlow, ConfigFlowResult
from homeassistant.helpers.network import NoURLAvailableError, get_url
from homeassistant.helpers.selector import BooleanSelector, TextSelector

from .const import CONF_PLAYBACK_USERNAME, CONF_PLAYER_NAME, DOMAIN
from .models import normalize_base_url, pending_filters

_SOURCE_FILTER_KEYS = (CONF_PLAYBACK_USERNAME, CONF_PLAYER_NAME, "source_filters_migrated")


def _saved_pairing(data: Mapping[str, Any]) -> dict[str, Any]:
    """Compare only push settings, never legacy credentials or filter migration."""
    if data.get("transport") != "push":
        return {}
    keys = ("transport", "ha_base_url", "receiver_id", "secret", "push_url")
    return {key: data[key] for key in keys if key in data}


def _filter_placeholder(value: str | None) -> str:
    if value is None:
        return "blank"  # Resolved to an instruction by the frontend translation.
    # A raw HTML block prevents Markdown parsing; escaped text stays literal and copyable.
    text = escape(value).replace("\r", "&#13;")
    return f"<pre><code>{text}</code></pre>"


def _push_schema(defaults: dict[str, Any], *, reconfigure: bool = False) -> vol.Schema:
    fields = {
        vol.Required("ha_base_url", default=defaults.get("ha_base_url", "")): TextSelector(),
    }
    if reconfigure:
        fields[vol.Optional("rotate_secret", default=False)] = BooleanSelector()
    return vol.Schema(fields)


class NavidromeNowPlayingConfigFlow(ConfigFlow, domain=DOMAIN):
    """Pair push receivers and reconfigure existing entries."""

    VERSION = 1
    MINOR_VERSION = 3

    def _ha_url(self) -> str:
        try:
            return get_url(self.hass, allow_external=False, allow_cloud=False)
        except NoURLAvailableError:
            return ""

    def _push_data(
        self, user_input: dict[str, Any], existing: dict[str, Any] | None = None
    ) -> dict[str, Any]:
        existing = existing or {}
        raw_url = user_input["ha_base_url"]
        if (
            not isinstance(raw_url, str)
            or len(raw_url) > 2048
            or any(c.isspace() for c in raw_url.strip())
        ):
            raise ValueError("invalid_url")
        base_url = normalize_base_url(raw_url)
        receiver_id = existing.get("receiver_id") or str(uuid4())
        secret = existing.get("secret")
        if not secret or user_input.get("rotate_secret") is True:
            secret = secrets.token_urlsafe(32)
        data = {
            "transport": "push",
            "ha_base_url": base_url,
            "receiver_id": receiver_id,
            "secret": secret,
            "push_url": f"{base_url}/api/navidrome_nowplaying/{receiver_id}",
        }
        for key in _SOURCE_FILTER_KEYS:
            if key in existing:
                data[key] = existing[key]
        return data

    async def async_step_user(self, user_input=None) -> ConfigFlowResult:
        """New installations never collect account credentials."""
        errors = {}
        if user_input is not None:
            try:
                self._pending = self._push_data(user_input)
            except (ValueError, KeyError, TypeError):
                errors["base"] = "invalid_url"
            else:
                self._reconfiguring = False
                return await self.async_step_pairing()
        return self.async_show_form(
            step_id="user",
            data_schema=_push_schema(user_input or {"ha_base_url": self._ha_url()}),
            errors=errors,
        )

    async def async_step_pairing(self, user_input=None) -> ConfigFlowResult:
        """Show the dedicated secret; activate only when the user finishes."""
        if user_input is not None:
            if self._reconfiguring:
                entry = self._get_reconfigure_entry()
                if _saved_pairing(entry.data) != self._original_pairing:
                    return self.async_abort(reason="pairing_changed")
                # The first v2 ACK may migrate filters while this form is open.
                for key in _SOURCE_FILTER_KEYS:
                    if key in entry.data:
                        self._pending[key] = entry.data[key]
                    else:
                        self._pending.pop(key, None)
                return self.async_update_reload_and_abort(
                    entry,
                    data=self._pending,
                    reason="reconfigure_successful",
                )
            return self.async_create_entry(title="Navidrome", data=self._pending)

        placeholders = {
            "scheme": urlsplit(self._pending["push_url"]).scheme,
            "push_url": self._pending["push_url"],
            "secret": self._pending["secret"],
            "filter_migration": "none",
        }
        if self._reconfiguring and (filters := pending_filters(self._pending)) is not None:
            username, player_name = filters
            placeholders.update(
                filter_migration="pending",
                playback_username=_filter_placeholder(username),
                player_name=_filter_placeholder(player_name),
            )
        return self.async_show_form(
            step_id="pairing",
            data_schema=vol.Schema({}),
            description_placeholders=placeholders,
            last_step=True,
        )

    async def async_step_reconfigure(self, user_input=None) -> ConfigFlowResult:
        """Switch legacy entries to push, replacing rather than merging secrets."""
        entry = self._get_reconfigure_entry()
        # Legacy data contributes filters only; never read account credentials.
        existing = {key: entry.data[key] for key in _SOURCE_FILTER_KEYS if key in entry.data}
        self._original_pairing = _saved_pairing(entry.data)
        existing.update(self._original_pairing)
        defaults = dict(existing)
        defaults.setdefault("ha_base_url", self._ha_url())
        errors = {}
        if user_input is not None:
            try:
                self._pending = self._push_data(user_input, existing)
            except (ValueError, KeyError, TypeError):
                errors["base"] = "invalid_url"
            else:
                self._reconfiguring = True
                return await self.async_step_pairing()
        return self.async_show_form(
            step_id="reconfigure",
            data_schema=_push_schema(defaults, reconfigure=bool(existing.get("secret"))),
            errors=errors,
        )
