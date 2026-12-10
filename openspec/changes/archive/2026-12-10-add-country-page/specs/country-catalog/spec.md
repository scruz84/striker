# Spec Delta

## REMOVED Requirements

### Requirement: Alphabetical country lists
**Reason**: The Leagues page no longer has country tabs; the rule moves to "Alphabetical country names", which names the country index instead.
**Migration**: None.

## ADDED Requirements

### Requirement: Alphabetical country names
Every UI list, menu or tab strip of countries SHALL be sorted by the country's name in the current UI language, using that language's collation (accent- and case-insensitive). It SHALL show that localized name. This covers the country index's regions, the onboarding country picker, the admin countries list and the admin seasons-by-country table.

#### Scenario: Country index in Spanish
- **WHEN** the active European countries are `de`, `en`, `es` and `fr` and the UI is in Spanish
- **THEN** the country index's Europe group reads "Alemania, España, Francia, Inglaterra"

#### Scenario: Country index in English
- **WHEN** the same countries are active and the UI is in English
- **THEN** the group reads "England, France, Germany, Spain"

#### Scenario: Accents do not push a name to the end
- **WHEN** Austria, Azerbaijan and Belgium are listed in Spanish
- **THEN** the order is "Austria, Azerbaiyán, Bélgica"

#### Scenario: Onboarding picker
- **WHEN** a new user with the UI in Spanish opens the country picker
- **THEN** the options show Spanish names ("Inglaterra", not "England") in alphabetical order

#### Scenario: Admin countries list
- **WHEN** an admin opens the world tab's countries list
- **THEN** all 211 countries are listed by localized name in alphabetical order, each with its code and its active state

#### Scenario: Language switch
- **WHEN** the user switches the UI language while a sorted country list is on screen
- **THEN** the list re-sorts by the names in the new language
