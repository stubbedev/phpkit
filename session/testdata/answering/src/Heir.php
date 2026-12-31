<?php

namespace Answering;

class Heir extends Base
{
    public function checks($value): void
    {
        \intdiv($value, 1);
    }

    final public function heirs($value): void
    {
        \intdiv($value, 1);
    }

    public function named(): void
    {
        /* named */
    }

    public function gives()
    {
        /* heir */
        return 'heir';
    }
}
