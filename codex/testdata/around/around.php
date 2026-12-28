<?php

namespace Around;

$top = 1;

function outer(): void
{
    $a = 1;
    function inner(): void
    {
        $b = 2;
    }
    $c = new class {
        public int $held = 1;
        public function run(): void
        {
            $d = 3;
        }
    };
    $e = 4;
}

final class Order
{
    const LIMIT = 3;

    public string $label {
        get {
            return 'label';
        }
    }

    public function __construct(
        private int $id,
    ) {
        $this->id = 1;
        if ($id) {
            class Late
            {
                public function late(): void {}
            }
        }
        $f = 1;
    }
}

$after = 1;
