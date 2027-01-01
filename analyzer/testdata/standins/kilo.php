<?php

namespace StandIns;

class Kilo extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'k';
    }

    protected function resets(): void
    {
    }

    public function __call(string $name, array $given): string
    {
        return $name;
    }
}
