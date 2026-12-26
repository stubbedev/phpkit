<?php

namespace ReadBefore;

final class Thrower
{
    public function make(): void
    {
        throw new \ValueError('never made');
    }

    public function makeHere(): void
    {
        $this->make();
    }
}
