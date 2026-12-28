<?php

namespace Shape;

class Meter
{
    use Bumps;

    public function run(): int
    {
        $this->bumps = 1;
        $this->label = 'run';
        $this->relabel();
        $kept = $this->bumps;
        $label = $this->label;

        return $label === null ? 0 : $kept;
    }
}
