<?php

namespace Answering;

class Crate extends Basket
{
    public function add(string $item): int
    {
        return parent::add($item);
    }

    public function steps(): int
    {
        $this->label = null;

        return 2;
    }

    public function packs(): int
    {
        $this->note = null;

        return 2;
    }
}
