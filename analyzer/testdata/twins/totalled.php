<?php

declare(strict_types=1);

namespace Twins;

final class Totalled extends Tool implements \Countable
{
    use Serves;

    protected string $label = 'totalled';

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
        $this->next = null;
        return ['totalled' => 1];
    }
}
