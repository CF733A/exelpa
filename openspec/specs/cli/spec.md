# CLI Specification

## Purpose
TBD ... Update Purpose after archive

## Requirements

### Requirement: Main Menu Structure
The console SHALL display a main menu with the following options: 
add owner, add account, exit.

#### Scenario: Main menu is displayed on start
- **GIVEN** the application starts
- **WHEN** the main menu is shown
- **THEN** the console SHALL display options: "1. Add Owner", "2. Add Account", "0. Exit"


### Requirement: Main Menu Navigation
The console SHALL react to key presses on the main menu by opening the corresponding submenu.

#### Scenario: User presses 1
- **GIVEN** the main menu is displayed
- **WHEN** the user presses "1"
- **THEN** the console SHALL show the "Add Owner" submenu

#### Scenario: User presses 2
- **GIVEN** the main menu is displayed
- **WHEN** the user presses "2"
- **THEN** the console SHALL show the "Add Account" submenu

#### Scenario: User presses 0
- **GIVEN** the main menu is displayed
- **WHEN** the user presses "0"
- **THEN** the application SHALL exit


### Requirement: Add Owner Submenu
The "Add Owner" submenu SHALL allow manual input of FirstName, LastName, and optional MiddleName.

#### Scenario: User enters owner details
- **GIVEN** the "Add Owner" submenu is displayed
- **WHEN** the user types FirstName, LastName, and optionally MiddleName
- **THEN** the console SHALL echo the entered values back to the screen for confirmation

#### Scenario: Owner is kept in memory for this session
- **GIVEN** an owner has been entered
- **WHEN** the input is confirmed
- **THEN** the application SHALL store the owner in an in-memory list, available for selection in "Add Account" during the current session only (no persistence, no database in this change)


### Requirement: Add Account Submenu
The "Add Account" submenu SHALL let the user choose between an existing owner (from the current session's in-memory list) or entering a new owner.

#### Scenario: "Add Account" submenu is displayed
- **GIVEN** the "Add Account" submenu is displayed
- **WHEN** the submenu is shown
- **THEN** the console SHALL display options: "1. Choose existing owner", "2. Create new owner", "3. Back", "0. Exit"

#### Scenario: User chooses an existing owner
- **GIVEN** at least one owner exists in the in-memory list
- **WHEN** the user selects "1. Choose existing owner"
- **THEN** the console SHALL display the list of owners entered during this session, and let the user pick one

#### Scenario: No existing owners available
- **GIVEN** no owner has been entered yet in this session
- **WHEN** the user selects "1. Choose existing owner"
- **THEN** the console SHALL display a message that no owners exist yet, and return to the "Add Account" submenu

#### Scenario: User creates a new owner from this submenu
- **GIVEN** the "Add Account" submenu is displayed
- **WHEN** the user selects "2. Create new owner"
- **THEN** the console SHALL show the "Add Owner" input flow, then return to "Add Account" with the newly created owner selected

#### Scenario: User enters account number
- **GIVEN** an owner has been selected or created
- **WHEN** the user types the account number
- **THEN** the console SHALL echo the entered account number back to the screen


### Requirement: Submenu Navigation
Every submenu SHALL provide a way to go back to the main menu and a way to exit the application.

#### Scenario: User presses back
- **GIVEN** any submenu is displayed
- **WHEN** the user selects "Back"
- **THEN** the console SHALL return to the main menu

#### Scenario: User presses exit from a submenu
- **GIVEN** any submenu is displayed
- **WHEN** the user presses "0"
- **THEN** the application SHALL exit