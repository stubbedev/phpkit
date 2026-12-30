<?php

declare(strict_types=1);

namespace App;

use App\Shapes\Kind;
use App\Shapes\Shape;

final class Circle extends Kind implements Shape
{
    public function name(): string
    {
        return 'circle';
    }
}

class Square implements Shape {}

enum Suit implements \Countable
{
    case Hearts;
}
