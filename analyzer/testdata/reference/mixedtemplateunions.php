<?php
namespace Mixedtemplateunions;

/** @template TValue */
interface Promised {}

/** @template-covariant TValue */
final class Out {}

/**
 * @template TValue
 * @implements Promised<TValue>
 */
final class Box implements Promised
{
    /**
     * @template TOther
     * @param TOther $other
     * @return Box<TValue|TOther>
     */
    public function either($other): Box { return new Box(); }

    /** @return Box<TValue|int> */
    public function orInt(): Box { return new Box(); }

    /**
     * @template TOther
     * @param (callable(): TOther)|null $f
     * @return Promised<($f is null ? TValue : TOther)>
     */
    public function then(?callable $f = null): Promised { return new Box(); }

    /** @return Box<mixed> */
    public function anything(): Box { return new Box(); }

    /**
     * @param Box<TValue|int> $box
     * @return Box<TValue|int>
     */
    public function same(Box $box): Box { return $box; }

    /**
     * @template TOther
     * @param TOther $other
     * @return Out<TValue|TOther>
     */
    public function out($other): Out { return new Out(); }
}
