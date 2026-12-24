<?php

final class UnknownSource
{
    public static function create(): mixed
    {
        $handle = connect_with_a_function_no_php_has();

        return $handle;
    }
}
