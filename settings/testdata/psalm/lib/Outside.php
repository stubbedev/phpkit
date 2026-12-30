<?php

namespace App;

final class Outside
{
    public function run(): int
    {
        $this->missing();
        $this->absent();
        \nowhere();

        return 'text';
    }
}
