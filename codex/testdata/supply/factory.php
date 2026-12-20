<?php

namespace Zoo;

class %s
{
    public function create(): \%s
    {
    }

    public function anonymous(): object
    {
        return new class {
            public function id(): int
            {
            }
        };
    }
}
