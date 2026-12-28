<?php

namespace Shape;

enum Suit: string
{
    case Hearts = 'h';
    case Spades = 's';

    public function red(): bool
    {
        return $this === self::Hearts;
    }
}
