<?php

namespace StandIns;

class Echoes extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): int
    {
        return 1;
    }

    protected function resets(): void
    {
    }

    public function testEchoes(): void
    {
    }

    private ?int $ownEchoes = null;
}
