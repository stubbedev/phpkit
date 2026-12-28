<?php

namespace App;

const LIMIT = DEFAULT_LIMIT + 1;

interface Sender { public function send(string $text): void; }

abstract class Base implements Sender
{
    public function __construct() { prepare(); }

    protected function log(string $text): void { echo $text; }
}

final class Mail extends Base
{
    public function send(string $text): void { $this->log($text); }
}

final class Letter extends Base
{
    public function send(string $text): void { fold($text); }

    public function unused(): void { neverCalled(); }
}

final class Meter
{
    public int $value { get => measure(); }

    public static int $count = 0;

    public const UNIT = self::WATT . "h";
    private const WATT = "W";
}

function main(Sender $sender): void
{
    $twice = fn (string $text) => twice($text);
    $sender->send($twice('a') . LIMIT);
    include __DIR__ . '/page.php';
}

function read(Meter $meter): int { return $meter->value; }

function made(): Sender { return new Mail(); }

function unit(): string { Meter::$count++; return Meter::UNIT; }

function open(string $name): void { $name(); }

function later(): object { return new class { public function run(): void { fold('x'); } }; }

function twice(string $text): string { return $text . $text; }
function fold(string $text): string { return \strrev($text); }
function measure(): int { return 1; }
function prepare(): void {}
function neverCalled(): void { neverCalled(); }
