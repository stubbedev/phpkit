<?php

namespace App\MadeOnce;

class Reader
{
    private $size;

    public function __construct() { $this->size = $this->size(); }

    public function size() { return $this->counted(); }

    public function counted() { return 1; }
}

function reader()
{
    static $made = null;
    if ($made) {
        return $made;
    }
    $made = new Reader();

    return $made;
}

function prepared()
{
    static $done = false;
    if ($done) {
        return;
    }
    $done = true;
    new Reader();
}

function run(): void
{
    prepared();
    echo reader()->size();
}
