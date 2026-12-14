import type { Component } from 'svelte';
import type { PluginDto } from '#lib/api/types.gen.js';

export type PluginSettingsProps = {
	plugin: PluginDto;
	saving: boolean;
	onSave: (settings: Record<string, unknown>) => Promise<void>;
};

export type KioskPluginProps = {
	settings: Record<string, unknown>;
};

const settingsModules = import.meta.glob<Component<PluginSettingsProps>>(
	'./plugin-extensions/settings/*.svelte',
	{ eager: true, import: 'default' }
);

const kioskModules = import.meta.glob<Component<KioskPluginProps>>(
	'./plugin-extensions/kiosk/*.svelte',
	{ eager: true, import: 'default' }
);

function moduleEntries<Props extends Record<string, unknown>>(
	modules: Record<string, Component<Props>>
) {
	const entries: [string, Component<Props>][] = [];
	for (const [path, component] of Object.entries(modules)) {
		const filename = path.slice(path.lastIndexOf('/') + 1);
		if (filename.endsWith('.svelte')) {
			entries.push([filename.slice(0, -7), component]);
		}
	}
	return entries;
}

export const pluginSettingsExtensions = new Map(moduleEntries(settingsModules));
export const kioskPluginExtensions = new Map(moduleEntries(kioskModules));
