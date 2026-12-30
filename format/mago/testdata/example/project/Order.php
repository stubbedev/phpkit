<?php
class Order {
  public function __construct(private array $lines, private string $currency) {}
  public function total(): int { return array_sum(array_map(fn($line) => $line->price * $line->amount, $this->lines)); }
}
