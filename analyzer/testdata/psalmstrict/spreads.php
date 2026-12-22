<?php

declare(strict_types=1);

namespace Spreads;

final class Spread
{
    public function spread(mixed ...$given): void
    {
        $this->two(...$given);
        $this->two(...func_get_args());
    }

    private function two(int $first, string $second): void
    {
        echo $first, $second;
    }

    /** @param array<string, mixed> $row */
    public function joined(array $row): string
    {
        return implode(',', $row);
    }
}
