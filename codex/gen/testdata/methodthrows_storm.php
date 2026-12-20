<?php

interface Seekable
{
    /**
     * @throws OutOfBoundsException
     */
    public function seek(int $offset): void;
}

interface Generic
{
    /**
     * @throws LogicException
     */
    public function get(): mixed;
}

interface Plain
{
    /**
     * @throws DomainException
     */
    public function plain(): void;
}

class Base implements Seekable
{
    /**
     * @throws RuntimeException
     */
    public function __construct() {}

    /**
     * @throws OutOfRangeException
     */
    public function seek(int $offset): void {}

    /**
     * @throws UnexpectedValueException
     */
    public function own(): void {}

    /**
     * @throws LengthException
     */
    public function stubbed(): void {}

    /**
     * @throws OverflowException
     */
    public function silent(): void {}
}

class Child extends Base implements Generic, Plain
{
    /**
     * Builds a child.
     */
    public function __construct() {}

    /**
     * Seeks.
     */
    public function seek(int $offset): void {}

    /**
     * @throws InvalidArgumentException
     */
    public function own(): void {}

    public function undocumented(): void {}

    /**
     * @throws UnderflowException
     */
    public function get(): mixed {}

    /**
     * Plain.
     */
    public function plain(): void {}
}

class Inheriting extends Base
{
    /**
     * Silent.
     */
    public function silent(): void {}
}
