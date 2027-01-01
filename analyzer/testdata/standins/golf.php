<?php

namespace StandIns;

class Golf extends OtherBase
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'g';
    }

    protected function resets(): void
    {
    }

    public function testGoes(): void
    {
    }

    private ?int $ownGoes = null;
}
