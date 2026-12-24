<?php

namespace App\StringReturns;

class Label
{
    protected string $text = 'a';

    /** @return non-empty-string */
    public function __toString(): string
    {
        return $this->text;
    }

    /** @return non-empty-string */
    public function name(): string
    {
        return $this->text;
    }
}
