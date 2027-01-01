<?php

namespace StandIns;

class Charlie extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'c';
    }

    protected function resets(): void
    {
    }

    public function testCuts(): void
    {
    }

    private ?array $ownCuts = null;
}
