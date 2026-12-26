<?php

namespace Readings\Calls;

function total($lines)
{
    return subtotal($lines) + shipping($lines);
}

function subtotal($lines)
{
    $sum = 0;
    foreach ($lines as $line) {
        $sum += price($line) * quantity($line);
    }
    return $sum;
}

function shipping($lines)
{
    return subtotal($lines) > free() ? 0 : fee();
}

function price($line)
{
    return quantity($line) > 10 ? round(fee() / 2) : fee();
}

function quantity($line)
{
    return count(parts($line));
}

function parts($line)
{
    return explode(separator(), $line);
}

function separator()
{
    return ',';
}

function free()
{
    return fee() * 10;
}

function fee()
{
    return 40;
}

function nested($depth)
{
    if ($depth === 0) {
        return [];
    }
    return ['child' => nested($depth - 1), 'fee' => fee()];
}

function usesCalls()
{
    $total = total(['a,b', 'c']);
    $free = free();
    $nested = nested(3);
    return [$total, $free, $nested];
}
