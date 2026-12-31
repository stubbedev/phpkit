<?php
namespace Followed;

class Rows
{
    public function rows(): \Generator { yield 1; }

    public function others(): \Generator { yield 1; }
}

function made(): \Generator { yield 1; }

function takes(int ...$all): int { return count($all); }
