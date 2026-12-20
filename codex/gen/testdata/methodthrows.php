<?php

interface Seekable
{
    public function seek(int $offset): void;
}

/**
 * @template T
 */
interface Generic
{
    public function get(): mixed;
}

interface Plain
{
    public function plain(): void;
}

class Base implements Seekable
{
    public function __construct() {}
    public function seek(int $offset): void {}
    public function own(): void {}
    public function stubbed(): void {}
    public function silent(): void {}
}

class Child extends Base implements Generic, Plain
{
    public function __construct() {}
    public function seek(int $offset): void {}
    public function own(): void {}
    public function undocumented(): void {}
    public function get(): mixed {}
    public function plain(): void {}
}

class Inheriting extends Base
{
    public function silent(): void {}
}
