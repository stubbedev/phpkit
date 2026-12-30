<?php

namespace App;

class Order
{
    public const CURRENCY = 'EUR';

    public ?string $note = null;

    private int $total = 0;

    public function __construct(private int $number)
    {
    }

    public function getNumber(): int
    {
        return $this->number;
    }

    public function getTotal(): int
    {
        return $this->total;
    }

    public function isShipped(): bool
    {
        return false;
    }

    public function hasDiscount(): bool
    {
        return true;
    }

    /** @return list<Line> */
    public function lines(): array
    {
        return [];
    }

    public function withNote(string $note): static
    {
        return $this;
    }

    protected function secret(): string
    {
        return '';
    }
}
