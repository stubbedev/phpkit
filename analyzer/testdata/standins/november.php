<?php

namespace StandIns;

class November extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'n';
    }

    protected function resets(): void
    {
    }

    public function unheard(int $n): int
    {
        return $n;
    }
}
