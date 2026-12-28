<?php

namespace App\MatchedAfter;

function letter(string $grade): bool
{
    $points = match ($grade) {
        'a' => 3,
        'b' => 2,
    };

    return $points > 1 && $grade === 'c';
}

/** @param 1|2 $number */
function documented(int $number): bool
{
    match ($number) {
        1 => pure(),
        2 => pure(),
    };

    return $number === 3;
}

function pure(): int
{
    return 1;
}

final class Written
{
    public mixed $held = null;

    /** @var array<string, mixed> */
    public array $items = [];

    public function with(string $value): static
    {
        $this->items[$value] = $value;

        return $this;
    }

    public function property(int $type): void
    {
        $this->with(match ($type) {
            1 => 'a',
            2 => 'b',
        })->held = $type;
    }

    public function item(int $type): void
    {
        $this->with(match ($type) {
            1 => 'a',
            2 => 'b',
        })->items['x'] = $type;
    }
}
