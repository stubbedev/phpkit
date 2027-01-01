<?php

namespace StandIns;

class Delta extends Base
{
    use Behaves, Reaches;

    /* own */

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'd';
    }

    protected function resets(): void
    {
        /* resets */
    }

    public function testDrops(): void
    {
    }

    private ?self $ownDrops = null;
}

/* beside */
