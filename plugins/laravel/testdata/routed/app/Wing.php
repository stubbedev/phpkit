<?php

namespace Store;

enum Wing: string
{
    case East = 'east';
    case West = 'west';

    public function door(): string
    {
        return 'wing.' . $this->value;
    }

    public function sign(): string
    {
        return match ($this) {
            self::East => 'sign.sunrise',
            self::West => 'sign.sunset',
        };
    }
}
