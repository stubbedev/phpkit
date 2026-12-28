<?php

namespace Clean\ConstantAnswers;

final class Polyfill
{
    public static function input()
    {
        return false;
    }

    private function supported()
    {
        return false;
    }

    public function first(): string|false
    {
        return $this->supported() ?: 'none';
    }

    public function second(): false
    {
        return $this->supported();
    }

    public function third(): int
    {
        if (self::input()) {
            return 1;
        }

        return $this->supported() ? 2 : 3;
    }
}

function input(): false
{
    return Polyfill::input();
}
