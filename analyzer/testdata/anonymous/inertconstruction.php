<?php

namespace Anonymous\InertConstruction;

class Plain
{
}

class Loud
{
    public function __construct()
    {
        echo 'x';
    }
}

function inert(string $c): void
{
    new Plain();
    new Loud();
    new class {};
    new class {
        public function __construct()
        {
            echo 'x';
        }
    };
    new class extends Plain {};
    new $c();
}
