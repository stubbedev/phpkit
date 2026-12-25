<?php

namespace ReusedKeys;

class Tags
{
    /** @var array<array<string>> */
    private array $tags = [];

    /** @param array<mixed> $names */
    public function tag(array $names, string $value): void
    {
        foreach ($names as $name) {
            $this->tags[$name] ??= [];
            $this->tags[$name][] = $value;
        }
    }

    /**
     * @param array<mixed> $names
     * @return array<int>
     */
    public function count(array $names): array
    {
        $counts = [];
        foreach ($names as $name) {
            if (empty($counts[$name])) {
                $counts[$name] = 0;
            }
            $counts[$name]++;
        }

        return $counts;
    }

    /** @param array<mixed> $names */
    public function read(array $names): void
    {
        foreach ($names as $name) {
            if (isset($this->tags[$name])) {
                echo implode(',', $this->tags[$name]);
            }
        }
    }
}

/** @param \ArrayAccess<string, int> $counts */
function counted(\ArrayAccess $counts, mixed $key): int
{
    return isset($counts[$key]) ? $counts[$key] + 1 : 1;
}

function rewritten(mixed $row, string $key): mixed
{
    $row[$key] = '';
    $row[$key] = 'a';
    $row['a'] = '';
    $row['a'] = 'a';

    return $row;
}
