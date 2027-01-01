<?php

namespace StandIns;

class Alpha extends Base
{
    use Behaves, Reaches;

    protected string $label;

    protected const LIMIT = 1;

    protected function name(): string
    {
        return 'a';
    }

    protected function resets(): void
    {
    }

    public function testAdds(): void
    {
    }

    private ?int $ownAdds = null;
}
