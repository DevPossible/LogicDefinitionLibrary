# Generated from example/reviews@1.0.0 sha256:695d1602a010135630d1d8a940c3b3abfe034a452f413d8b8f83001772799e4c. Change publisher cases and regenerate.
@ldl @example-reviews
Feature: Sales review operations for the selected application

  @sales.reviews.status.approved @rule.S1
  Scenario: Read the status of an approved review
    Given review Q1 has status Approved
    When I invoke sales.reviews.status with ["Q1"]
    Then the result equals "Approved"

  @sales.reviews.note.empty @rule.N1
  Scenario: Distinguish a null note from a missing review
    Given review Q1 exists with a null note
    When I invoke sales.reviews.note with ["Q1"]
    Then the result equals null

  @sales.reviews.summary.found @rule.R1
  Scenario: Show the approved status even when the note is null
    Given review Q1 has status Approved and a null note
    When I invoke sales.reviews.summary with ["Q1"]
    Then the result equals {"note":null,"status":"Approved"}

  @sales.reviews.summary.missing @rule.R1
  Scenario: Skip the note lookup when the review is missing
    Given review Q2 has no matching status
    When I invoke sales.reviews.summary with ["Q2"]
    Then the error code is NOT_FOUND
    And no note lookup occurs
