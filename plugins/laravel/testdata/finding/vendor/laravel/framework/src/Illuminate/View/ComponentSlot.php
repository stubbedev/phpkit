<?php

namespace Illuminate\View;

class ComponentSlot implements \Stringable
{
    public function isEmpty(): bool
    {
        return true;
    }

    public function __toString(): string
    {
        return '';
    }
}
