<?php

declare(strict_types=1);

namespace Twins;

final class Tallied extends Tool implements \Countable
{
    use Serves;

    protected string $label = 'tallied';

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
        
        return ['tallied' => 1];
    }
}
