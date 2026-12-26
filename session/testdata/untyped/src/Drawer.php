<?php

namespace Shop;

final class Drawer
{
    private bool $open = true;

    public function isShut(): bool
    {
        return !$this->open;
    }

    public function push(int $force): int
    {
        if ($force > 1) {
            $this->open = false;
        }

        return $force;
    }
}
