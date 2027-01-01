<?php

namespace StandIns;

class Oscar extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'o';
    }

    protected function resets(): void
    {
        $this->label = 'o';
    }

    public function testOpens(): void
    {
    }

    private ?int $ownOpens = null;
}
