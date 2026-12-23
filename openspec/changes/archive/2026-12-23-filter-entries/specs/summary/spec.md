# Spec Delta

## ADDED Requirements

### Requirement: Summary under a filter
While a filter is applied or being typed, the Summary panel SHALL count only the entries the list shows, its title SHALL read `Summary · filtered`, and a day with no listed entries SHALL say `no matches` instead of `nothing tracked`.

#### Scenario: Filtered week
- **WHEN** the terminal is 140 columns wide and the filter `acme` is applied
- **THEN** the Summary panel's title reads `Summary · filtered` and its project rows show only ACME

#### Scenario: Unfiltered
- **WHEN** no filter is applied
- **THEN** the Summary panel's title reads `Summary`
