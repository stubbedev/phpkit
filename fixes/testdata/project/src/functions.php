<?php

declare(strict_types=1);

namespace App\Text;

const WIDTH = 80;

function wrapped(string $text): string
{
    return wordwrap($text, WIDTH);
}
