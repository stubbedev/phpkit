<?php

namespace UnsetCharacters;

final class Texts
{
    protected string $value = 'a';

    /** @var array<string, string> */
    private array $texts = [];

    public function offsets(mixed $offset, string $text, ?string $maybe, int $number): void
    {
        unset($this->value[$offset]);
        unset($text[0]);
        unset($maybe[0]);
        unset($number[0]);
        unset($this->texts['a'][0]);
        unset($this->texts['a']);
    }

    /** @param array<string, string>|string $either */
    public function either(array|string $either): void
    {
        unset($either['a']);
    }
}
