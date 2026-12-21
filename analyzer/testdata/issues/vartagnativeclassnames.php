<?php

namespace VarTagNativeClassNames;

class Model
{
}

final class Sub extends Model
{
}

function untyped()
{
    return 1;
}

/**
 * @param Model $documented
 */
function declared(Model $model, object $object, $documented, ?Model $nullable, Model|Sub $union, \Countable $countable): void
{
    /** @var int $int */
    $int = $model::class;
    /** @var class-string<Model> $classString */
    $classString = $model::class;
    /** @var class-string<Sub> $subclass */
    $subclass = $model::class;
    /** @var class-string<Model> $fromObject */
    $fromObject = $object::class;
    /** @var int $fromDocumented */
    $fromDocumented = $documented::class;
    /** @var literal-string $literal */
    $literal = $model::class;
    /** @var 'VarTagNativeClassNames\Model' $named */
    $named = $model::class;
    /** @var class-string<Model> $fromNullable */
    $fromNullable = $nullable::class;
    /** @var class-string<Sub> $fromUnion */
    $fromUnion = $union::class;
    /** @var mixed $anything */
    $anything = $countable::class;
    if ($object instanceof Sub) {
        /** @var string $final */
        $final = $object::class;
        var_dump($final);
    }
    var_dump($int, $classString, $subclass, $fromObject, $fromDocumented, $literal, $named, $fromNullable, $fromUnion, $anything);
}

function written(Model $model, Model $branched, Model $referenced, Model $aliased, bool $flag): void
{
    $model = untyped();
    if ($flag) {
        $branched = untyped();
    }
    settype($referenced, 'int');
    $alias = &$aliased;
    $alias = 1;
    /** @var int $reassigned */
    $reassigned = $model::class;
    /** @var int $inBranch */
    $inBranch = $branched::class;
    /** @var int $byReference */
    $byReference = $referenced::class;
    /** @var int $throughAlias */
    $throughAlias = $aliased::class;
    var_dump($reassigned, $inBranch, $byReference, $throughAlias);
}
