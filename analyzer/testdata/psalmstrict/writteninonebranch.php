<?php

namespace WrittenInOneBranch;

final class Box
{
    /** @var mixed */
    public $held;
}

final class Name
{
    public string $text = 'inner';
}

function text(Box $box, bool $list, mixed $given, string $key): mixed
{
    if ($list) {
        $box->held = [$given, 's' . $key => 2];
    }

    return $box->held->text;
}

function textOnly(Box $box, bool $list, string $key): mixed
{
    if ($list) {
        $box->held = ['s' . $key => 2];
    }

    return $box->held->text;
}

function guarded(Box $box, bool $list, mixed $given, string $key): mixed
{
    if ($list) {
        $box->held = [$given, 's' . $key => 2];
    }
    if (is_object($box->held)) {
        return 'object';
    }

    return $box->held === null ? 'null' : 'other';
}

final class Rows
{
    /** @var array<array-key, mixed> */
    private array $rows = [];

    /** @return array<array-key, mixed> */
    public function declaredArray(bool $list, mixed $given, string $key): array
    {
        if ($list) {
            $this->rows = [$given, 's' . $key => 2];
        }

        return $this->rows;
    }
}

final class Shared
{
    /** @var mixed */
    public static $held;
}

function outsideOfClass(bool $list, mixed $given, string $key): mixed
{
    if ($list) {
        Shared::$held = [$given, 's' . $key => 2];
    }

    return Shared::$held->text;
}
