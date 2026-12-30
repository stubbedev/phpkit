<?php

namespace App;

final class Second
{
    public function run(): int
    {
        $this->missing();
        $this->absent();
        \nowhere();

        return 'text';
    }
}
