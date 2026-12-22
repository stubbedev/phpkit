<?php

namespace PsalmOnly\Conditions;

/** @deprecated use Fresh */
class Stale
{
    public const NAME = 'stale';

    public static int $count = 0;

    public static function make(): int
    {
        return 1;
    }
}

final class Reads
{
    /** @param list<string> $lines */
    public function each(array $lines, ?string $line): int
    {
        $read = 0;
        while ($line && $read < 3) {
            $read++;
            $line = $lines[$read] ?? null;
        }
        if ($read > 1 && $line) {
            return $read;
        }
        if ($line || $read > 2) {
            return 0;
        }

        return Stale::make() + Stale::$count;
    }

    public function patterns(string $word, string $given): int
    {
        $quoted = <<<PATTERN
            /^{$word}$/
            PATTERN;

        return (int) preg_match($quoted, $word) + (int) preg_match($given, $word);
    }
}
