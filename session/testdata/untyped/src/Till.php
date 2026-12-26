<?php

namespace Shop;

final class Till
{
    use Counts;

    private $open = false;

    public function rate()
    {
        return $this->rate;
    }

    public function close()
    {
        $this->open = false;
    }

    public function isOpen()
    {
        return $this->open;
    }
}
