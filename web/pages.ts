// pageOf is the page of a route as lib's backoffice counts it: the route without its groups, "/(app)/events/[id]" is "/events/[id]".
export const pageOf = (routeId: string) => routeId.replace(/\/\([^/]+\)/g, '') || '/';
