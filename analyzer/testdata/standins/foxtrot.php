<?php

namespace StandIns;

class Foxtrot extends Base
{
    use Behaves, Reaches;

    protected array $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'f';
    }

    protected function resets(): void
    {
    }

    public function testFinds(): void
    {
    }

    private ?int $ownFinds = null;
}
