<?php

namespace App;

class Item
{
    public string $label = '';

    public bool $hidden = false;

    /** @var list<string>|null */
    public ?array $tags = null;
}
