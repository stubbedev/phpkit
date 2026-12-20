<?php

namespace App\MethodExists;

final class Item
{
    public function use(): void
    {
    }
}

final class Holder
{
    public function get(): ?Item
    {
        return random_int(0, 1) === 1 ? new Item() : null;
    }

    /** @phpstan-assert-if-true !null $this->get() */
    public function has(): bool
    {
        return $this->get() !== null;
    }
}

function guarded(Holder $holder): void
{
    if (method_exists($holder, 'get')) {
        $holder->get()->use();
    }
}

function asserted(Holder $holder): void
{
    if ($holder->has() && method_exists($holder, 'get')) {
        $holder->get()->use();
    }
}

function remembered(Holder $holder): void
{
    if ($holder->missing() !== null) {
        $holder->missing();
    }
}
