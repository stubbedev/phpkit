<?php

namespace App\BuiltinArgumentWrites;

final class Flag
{
    public bool $on = true;
}

/** @param \SplObjectStorage<Flag, mixed> $storage */
function unlistedVoidMethod(\SplObjectStorage $storage, Flag $flag): void
{
    $flag->on = false;
    $storage->attach($flag);
    if ($flag->on) {
        echo 'written';
    }
}

/** @param \SplObjectStorage<Flag, mixed> $storage */
function pureMethod(\SplObjectStorage $storage, Flag $flag): void
{
    $flag->on = false;
    echo $storage->contains($flag) ? 'in' : 'out';
    if ($flag->on) {
        echo 'kept';
    }
}

/** @param \SplMinHeap<Flag> $heap */
function anyEffectMethod(\SplMinHeap $heap, Flag $flag): void
{
    $flag->on = false;
    $heap->insert($flag);
    if ($flag->on) {
        echo 'written';
    }
}

/** @param \ArrayObject<int, Flag> $list */
function voidMethod(\ArrayObject $list, Flag $flag): void
{
    $flag->on = false;
    $list->append($flag);
    if ($flag->on) {
        echo 'written';
    }
}

function constructed(Flag $flag): void
{
    $flag->on = false;
    $list = new \ArrayObject([$flag]);
    if ($flag->on) {
        echo $list->count();
    }
}

function writtenParameter(\ReflectionProperty $property, Flag $flag, Flag $value): void
{
    $flag->on = false;
    $value->on = false;
    $property->setRawValue($flag, $value);
    if ($flag->on) {
        echo 'written';
    }
    if ($value->on) {
        echo 'kept';
    }
}

function unlistedVoidParameter(\ReflectionProperty $property, Flag $flag): void
{
    $flag->on = false;
    $property->setValue($flag, true);
    if ($flag->on) {
        echo 'written';
    }
}

function printed(Flag $flag): void
{
    $flag->on = false;
    var_dump($flag);
    if ($flag->on) {
        echo 'kept';
    }
}

function unlistedFunction(Flag $flag): void
{
    $flag->on = false;
    echo json_encode($flag);
    if ($flag->on) {
        echo 'kept';
    }
}

/** @implements \IteratorAggregate<int, Flag> */
final class Flags implements \IteratorAggregate
{
    public bool $read = false;

    /** @return \ArrayIterator<int, Flag> */
    public function getIterator(): \ArrayIterator
    {
        $this->read = true;
        return new \ArrayIterator([new Flag()]);
    }
}

function anyEffectFunction(Flags $flags): void
{
    $flags->read = false;
    echo iterator_count($flags);
    if ($flags->read) {
        echo 'written';
    }
}

final class Span extends \DateInterval
{
    public bool $on = true;
}

function fluentMethod(\DateTime $date, Span $span): void
{
    $span->on = false;
    $date->add($span);
    if ($span->on) {
        echo 'kept';
    }
}

function directory(): void
{
    readdir();
    socket_clear_error();
}
