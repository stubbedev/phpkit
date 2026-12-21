<?php

namespace VarTagNativeCaptured;

interface Left
{
}

interface Right
{
}

class Model
{
}

class Other
{
}

function captured(Model $model): void
{
    $use = function () use ($model): void {
        /** @var class-string<Other> $name */
        $name = $model::class;
        echo $name;
    };
    $nested = fn (): string => (function () use ($model): string {
        /** @var class-string<Other> $inner */
        $inner = $model::class;
        return $inner;
    })();
    $param = static function (Model $m): void {
        /** @var class-string<Other> $arg */
        $arg = $m::class;
        echo $arg;
    };
    $use();
    echo $nested();
    $param($model);
}

function intersected(Left&Right $both): void
{
    /** @var class-string<Model> $model */
    $model = $both::class;
    /** @var class-string<Left> $left */
    $left = $both::class;
    /** @var class-string<Left&Right> $exact */
    $exact = $both::class;
    echo $model, $left, $exact;
}

function implicitlyNullable(?Model $model): void
{
    $nullable = static function (Model $m = null): void {
        /** @var class-string<Model> $arg */
        $arg = $m::class;
        echo $arg;
    };
    $nullable($model);
}
