<?php

namespace Shop;

class Order extends Document implements Payable
{
    use Numbered;

    public function title(): string
    {
        return 'Order ' . $this->number();
    }

    public function due(): int
    {
        return self::TERM;
    }

    public function late(int $days): bool
    {
        return $days > Terms::STRICT;
    }
}
