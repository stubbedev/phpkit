<?php

final class TypedArray
{
    public static array $words = [];
}

$throws = false;
try {
    TypedArray::$words = false;
} catch (TypeError) {
    $throws = true;
}

return $throws && TypedArray::$words === [];
