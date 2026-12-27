<?php

namespace Undeclared\Supplied;

final class Filler
{
    public function fill(&$value)
    {
        $value = 'x';
    }
}
