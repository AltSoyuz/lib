/** A page of the navigation. under: other addresses it stands for, such as the pages listed by the tab of a phone. */
export type NavItem = { href: string; label: string; icon: string; under?: string[] };
/** A group of the sidebar; an app with few pages has one, without a label. */
export type NavGroup = { label?: string; items: NavItem[] };

const covers = (root: string, path: string) => path === root || (root !== '/' && path.startsWith(`${root}/`));

/** The item a page belongs to: the one with the longest address over it, none when no item covers it. "/" covers itself only. */
export function currentItem<T extends NavItem>(items: T[], path: string): T | undefined {
	let best: T | undefined;
	let length = 0;
	for (const item of items)
		for (const root of [item.href, ...(item.under ?? [])])
			if (covers(root, path) && root.length > length) {
				best = item;
				length = root.length;
			}
	return best;
}
