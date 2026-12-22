<?php

declare(strict_types=1);

namespace Keys;

final class Offsets
{
    /** @var array<array-key, int> */
    private array $held = [];

    /** @param array<array-key, int> $row */
    public function read(array $row, iterable $keys, mixed $value): void
    {
        foreach ($keys as $key) {
            echo $row[$key];
        }
        $made = [$value => 1, 'a' => 2];
        $row[$value] = 1;
        $this->held[$value] = 1;
        echo count($made) + count($row);
    }

    /** @param array<array-key, int> $row */
    public function proven(array $row, mixed $key): void
    {
        if (isset($row[$key])) {
            echo $row[$key];
        }
    }

    /** @param array<string, mixed> $row */
    public function cast(array $row, mixed $key): void
    {
        $text = (string) $row[$key];
        echo $text, json_encode($row[$key]);
    }

    /** @param array<array-key, int> $row */
    public function summed(array $row, mixed $at): void
    {
        echo $row[$at + 1];
    }
}
