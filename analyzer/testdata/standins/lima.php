<?php

namespace StandIns;

class Lima extends Base
{
    use Behaves, Reaches;

    /* own */

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'l';
    }

    protected function resets(): void
    {
        /* resets */
    }

    public function testKnows(): void
    {
    }

    private ?int $ownKnows = null;
}

/* beside */
