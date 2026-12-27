<?php

namespace Agreed\StringLengths;

final class Text
{
    /** @return non-empty-string */
    public function longer(string $text): string
    {
        assert(strlen($text) > 0);
        return $text;
    }

    /** @return non-empty-string */
    public function shorterThan(string $text): string
    {
        return 0 < strlen($text) ? $text : 'x';
    }

    /** @return non-empty-string */
    public function notZero(string $text): string
    {
        return strlen($text) !== 0 ? $text : 'x';
    }

    /** @return non-empty-string */
    public function truthy(string $text): string
    {
        if (!strlen($text)) {
            return 'x';
        }
        return $text;
    }

    /** @return non-empty-string */
    public function exact(string $text): string
    {
        return strlen($text) === 3 ? $text : 'x';
    }

    /** @return non-falsy-string */
    public function two(string $text): string
    {
        return strlen($text) > 1 ? $text : 'x';
    }

    /** @return non-empty-string */
    public function characters(string $text): string
    {
        return mb_strlen($text) >= 1 ? $text : 'x';
    }

    /**
     * @param array<string> $matches
     * @return non-empty-string
     */
    public function item(array $matches): string
    {
        if (isset($matches['a']) && strlen($matches['a']) > 0) {
            return str_replace('""', '"', $matches['a']);
        }
        return 'x';
    }

    /** @return non-empty-string */
    public function none(string $text): string
    {
        if (strlen($text) > 0) {
            return 'x';
        }
        return $text;
    }

    /** @return non-empty-string */
    public function atMost(string $text, int $length): string
    {
        return strlen($text) <= $length ? $text : 'x';
    }

    /** @return non-falsy-string */
    public function one(string $text): string
    {
        return strlen($text) > 0 ? $text : 'x';
    }
}
