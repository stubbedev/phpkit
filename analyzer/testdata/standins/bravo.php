<?php

namespace StandIns;

class Bravo extends Base
{
    use Behaves, Reaches;

    /* own */

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'b';
    }

    protected function resets(): void
    {
        /* resets */
    }

    public function testBrings(): void
    {
    }

    private ?string $ownBrings = null;
}

/* beside */
