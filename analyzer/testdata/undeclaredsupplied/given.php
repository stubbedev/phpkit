<?php

namespace Undeclared\Supplied;

final class Passes
{
    private $passed = 1;
    private $kept = 1;

    public function pass(Filler $filler)
    {
        $filler->fill($this->passed);
    }

    public function read()
    {
        $passed = $this->passed;
        $kept = $this->kept;

        return [$passed, $kept];
    }
}
