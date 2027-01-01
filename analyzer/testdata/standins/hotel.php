<?php

namespace StandIns;

class Hotel extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 'many';

    protected function name(): string
    {
        return 'h';
    }

    protected function resets(): void
    {
    }

    public function testHolds(): void
    {
    }

    private ?int $ownHolds = null;
}
