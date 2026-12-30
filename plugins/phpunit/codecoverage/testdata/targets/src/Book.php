<?php

namespace Shop;

final class Book extends Item
{
    public function title(): string
    {
        return 'book';
    }
}

class Unsold
{
}
