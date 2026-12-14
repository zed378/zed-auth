// The plugin hardcodes the accessible name separately from its translated placeholder.
module.exports = function (source) {
  return source
    .replace('aria-label="Search"', 'aria-label={translate({id: "theme.SearchBar.label", message: "Search"})}')
    .replace('<SearchPageContent />', '<main><SearchPageContent /></main>');
};
