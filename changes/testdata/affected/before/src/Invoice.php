<?php

namespace Shop;

final class Invoice extends Order
{
    public function number(): string
    {
        return '1';
    }
}
