<?php

declare(strict_types=1);

namespace Coercions;

use Closure;

final class Parts
{
    /** @var array<string, int> */
    public array $counts = [];

    /** @param array<string, int> $row */
    public function typed(array $row): void
    {
        $this->counts = $row;
    }

    /** @param array<string, mixed> $row */
    public function values(array $row): void
    {
        $this->typed($row);
        $this->counts = $row;
    }

    /** @param list<int> $numbers */
    public function numbers(array $numbers): void
    {
        echo count($numbers);
    }

    /** @param array<int, mixed> $row */
    public function notAList(array $row): void
    {
        $this->numbers($row);
    }

    /** @param array<string, string> $row */
    public function mismatched(array $row): void
    {
        $this->typed($row);
    }

    /**
     * @param array<array-key, int> $row
     * @return array<string, int>
     */
    public function returned(array $row): array
    {
        return $row;
    }

    /** @param Closure(int): int $wanted */
    public function wants(Closure $wanted): int
    {
        return $wanted(1);
    }

    public function plain(Closure $any): int
    {
        return $this->wants($any);
    }

    /** @param array<int> $names */
    public function key(array $names): void
    {
        foreach ($names as $key => $name) {
            $this->named($key);
            echo $name;
        }
    }

    public function named(string $name): void
    {
        echo $name;
    }
}
