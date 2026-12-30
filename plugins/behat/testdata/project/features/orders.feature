# a comment
@shop @billing # not a tag
Feature: Orders
  As a shop
  Feature: this is still the description

  Background: a shop
    Given there is a shop

  @fast
  Scenario: An empty order
    When I order nothing
    Then the total is "0"
      """
      Scenario: not one
      @no
      """
    And * is part of the text

  @table @slow
  Scenario Outline: Totals of <count>
    Given I have <count> items
      | name | price |
      | book | 3     |
    * the total is <total>

    Examples: few
      | count | total |
      | 1     | 3     |
      # | 5 | 15 |
      | 2     | 6     |

    @many
    Examples:
      | count | total |
      | 100   | 300   |

  @rule
  Rule: Members pay less

    Background:
      Given I am a member

    Example: One item
      Then the total is 2
