proposal.md
markdown
# [Название]

## Why
Одно-два предложения: зачем это нужно, какую проблему решает.

## What Changes
- Список того, что добавляется, по пунктам

## Out of scope
- Что явно НЕ делаем в рамках этого change


specs/<module>/spec.md
markdown
# [Module] Spec Delta

## ADDED Requirements

### Requirement: [Название правила]
[Одно нормативное предложение: "The system SHALL ..."]

#### Scenario: [Конкретный проверяемый случай]
- **GIVEN** [входные данные/исходное состояние]
- **WHEN** [одно конкретное действие]
- **THEN** [проверяемый результат]

(повторяй Requirement+Scenario для каждого отдельного правила)

design.md
markdown
# Design: [Название]

## Architecture
Как технически устроено: пакеты, функции, паттерны.

## Technical Decisions
- Почему выбрано именно так


tasks.md
markdown
# Tasks

- [ ] Конкретный шаг
- [ ] Следующий шаг