<?php

namespace Answering;

class Base
{
    public static ?string $name = null;
    public static int $count = 0;
    public ?string $held = null;

    public function takes($value): void
    {
        /* takes */
    }

    public function checks($value): void
    {
    }

    public function gives()
    {
        /* gives */
        return 1;
    }

    public function fluent(): static
    {
        /* fluent */
        return $this;
    }

    public function fills(): void
    {
        $this->held = 'held';
    }

    public function drops(): void
    {
        $this->held = null;
    }

    public function touches(Base $base): void
    {
        /* touches */
    }

    public static function other()
    {
        /* other */
        return 1;
    }

    public static function runs(): void
    {
        /* runs */
    }
}

function taken($value): void
{
    /* taken */
}

function again($value, int $depth): void
{
    /* again */
}
