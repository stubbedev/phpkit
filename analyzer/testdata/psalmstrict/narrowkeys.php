<?php

namespace NarrowKeys;

final class Counts
{
    /**
     * @param array<class-string, int> $byClass
     * @param array<string, int> $byName
     * @param array<int, int> $byNumber
     * @param array<non-empty-string, int> $byText
     */
    public function read(array $byClass, array $byName, array $byNumber, array $byText, string $name, int $number, int|string $either): int
    {
        return $byClass[$name] + $byName[$number] + $byNumber[$name] + $byText[$name] + $byName[$either] + $byNumber[$either] + $byClass[$either];
    }

    /**
     * @param array<class-string, int> $byClass
     * @param array<'a'|'b', int> $byLetter
     * @param array<int<0, 5>, int> $byDigit
     * @param array<int> $any
     * @param class-string $class
     */
    public function silent(array $byClass, array $byLetter, array $byDigit, array $any, string $class, string $name, int $number): int
    {
        if (!isset($byClass[$name])) {
            return $byClass[$name] ?? 0;
        }

        return $byClass[$name] + $byClass[$class] + $byLetter[$name] + $byDigit[$number] + $any[$name];
    }
}
