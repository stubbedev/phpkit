<?php

namespace StandIns;

class India extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'i';
    }

    protected function resets(): void
    {
    }

    public function testEnds(): void
    {
    }

    private ?int $ownEnds = null;
}

class Juliet extends India
{
    protected string $label = 'juliet';

    protected function resets(): void
    {
        $this->label = 'b';
    }
}
