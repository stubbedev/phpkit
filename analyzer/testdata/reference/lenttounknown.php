<?php

namespace LentToUnknown;

final class Holder
{
    /** @var list<int> */
    private array $a = [];

    private function unknown(): bool
    {
        nothing($this->a);

        return true;
    }

    private function counted(): bool
    {
        return count($this->a) > 0;
    }

    public function run(): void
    {
        if ($this->a === []) {
            return;
        }
        $this->unknown();
        if ($this->a === []) {
            echo 'might be';
        }
    }

    public function kept(): void
    {
        if ($this->a === []) {
            return;
        }
        $this->counted();
        if ($this->a === []) {
            echo 'never';
        }
    }
}
