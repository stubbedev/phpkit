<?php

declare(strict_types=1);

namespace Twins;

final class Summed extends Tool implements \Countable
{
    use Serves;

    protected string $label = 'summed';

    public function count(): int
    {
        return $this->served;
    }

    protected function handle(string $input): string
    {
        return $this->shortName();
    }

    public function schema(): array
    {
        
        return ['summed' => 1];
    }
}
