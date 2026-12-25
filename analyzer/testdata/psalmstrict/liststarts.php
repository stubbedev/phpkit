<?php

namespace ListStarts;

final class Positions
{
    /**
     * @param list<string> $names
     * @param array<int, string> $numbered
     */
    public function last(array $names, array $numbered, bool $fromEnd, int $any): string
    {
        $position = $fromEnd ? \count($names) - 1 : 0;

        return $names[$position].$names[\count($names) - 2].$numbered[$position].$names[$any].($names[$position] ?? '');
    }

    /** @param non-empty-list<string> $names */
    public function lastOfSome(array $names): string
    {
        return $names[\count($names) - 1];
    }

    /** @param list<string> $names */
    public function has(array $names, bool $fromEnd): bool
    {
        return isset($names[$fromEnd ? \count($names) - 1 : 0]);
    }
}
