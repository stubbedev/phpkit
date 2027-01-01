<?php

namespace StandIns;

class Mike extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'm';
    }

    protected function resets(): void
    {
    }

    public function testMeets(): void
    {
    }

    private ?int $ownMeets = null;
}
