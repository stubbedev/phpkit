<?php

namespace Illuminate\View;

class InvokableComponentVariable implements \Stringable
{
    public function __invoke(): mixed
    {
        return null;
    }

    public function __toString(): string
    {
        return '';
    }
}
