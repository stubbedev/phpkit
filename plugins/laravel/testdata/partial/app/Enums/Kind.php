<?php
namespace App\Enums;

enum Kind: string
{
    case Counter = 'counter';
    case Gauge = 'gauge';
}
