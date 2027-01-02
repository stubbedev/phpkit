<?php

declare(strict_types=1);

namespace App;

final class Redundant
{
    private int $seen = 0;

    public function holds(int $number, string $text, ?self $other): string
    {
        if (is_int($number)) {
            $text .= 'a';

            $text .= 'b';
        }
        if (is_int($number) && $text !== 'x') {
            $text .= 'c';
        }
        if ($text === 'y' && !is_string($number)) {
            $text .= 'd';
        }
        if (is_int($number)) {
            $text .= 'e';
        } else {
            $text .= 'f';
        }
        $kind = is_int($number) ? 'int' : 'other';
        $kind .= is_string($text) ? $text : $this->text($number);
        if ($text === 'z') {
            $text .= 'g';
        } elseif (is_int($number)) {
            $text .= 'h';
        }
        if ($other instanceof self || is_int($number)) {
            $text .= 'i';
        }
        $both = is_int($number) && $other;

        return $kind . $text . ($both ? 'j' : 'k');
    }

    public function never(int $number, string $text): string
    {
        if (is_string($number)) {
            $text .= 'a';
        } elseif ($text === 'b') {
            $text .= 'c';
        } elseif (is_array($number)) {
            $text .= 'd';
        } else {
            $text .= 'e';
        }
        if (is_string($number)) {
            return 'f';
        }

        while (is_string($number)) {
            $text .= 'g';
        }
        if (!is_int($number)) {
            return 'h';
        } else {
            $text .= 'i';
        }

        return $text . (is_string($number) ? 'j' : 'k');
    }

    /** @param int $number */
    public function documented($number, string $text): string
    {
        if (is_int($number)) {
            $text .= 'a';
        }

        return $text;
    }

    public function left(int $number, string $text): \Generator
    {
        // What is said stays with what it is about.
        if (is_int($number) /* always */) {
            $text .= 'a';
        } else {
            yield 1;
        }
        if (is_string($number)) {
            yield $text;
        }
        if (is_int($this->counted($number))) {
            $text .= 'b';
        }
        $value = is_int($number);
        if (is_int($number)) {
            $text .= <<<'TEXT'
                    c
                d
                TEXT;
        }

        return $value ? $text : $number;
    }

    private function counted(int $number): int
    {
        return $this->seen += $number;
    }

    private function text(int $number): string
    {
        return (string) $number;
    }

    public function set(int $number, ?string $text): string
    {
        if (isset($number)) {
            $text .= 'a';
        }
        if (isset($number, $text)) {
            $text .= 'b';
        }
        $none = '';
        $text .= empty($none) ? 'c' : 'd';

        return $text . $none;
    }
}
