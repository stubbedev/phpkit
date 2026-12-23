<?php

declare(strict_types=1);

namespace Twins;

final class Counted extends Tool implements \Countable
{
    use Serves;

    protected string $label = 'counted';

    public function count(): int
    {
        return $this->served;
    }

    protected function handle(string $input): string
    {
        return $input;
    }

    public function schema(): array
    {
        
        return ['counted' => 1];
    }
}
