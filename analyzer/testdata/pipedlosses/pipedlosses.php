<?php

declare(strict_types=1);

namespace PipedLosses;

interface Between
{
    public function run(): void;
}

final class Name
{
    private ?string $text = null;

    public function __construct(string $text)
    {
        $this->text = $text;
    }

    public function drop(string $text): void
    {
        $this->text = $text |> self::none(...);
    }

    private static function none(string $text): ?string
    {
        return $text === '' ? $text : null;
    }

    public function textAfter(Between $between): string
    {
        if ($this->text === null) {
            return '';
        }
        $between->run();

        return $this->text;
    }
}
