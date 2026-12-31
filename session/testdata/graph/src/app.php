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

final class Label
{
    public function __construct(private Sender $sender) {}

    public function __toString(): string { $this->sender->send('shown'); return 'label'; }
}

function untyped(mixed $object): void { $object->send('a'); $object->nothing(); }
function undeclared(\Missing\Thing $thing): void { $thing->send('a'); $thing->size = 1; }
function shows(Label $label): string { return "<$label>"; }
function overwrites(Sender $sender, Meter $meter, \Missing\Thing $thing): void
{
    $sender = $meter;
    $meter = $thing;
    $thing = 1;
}
function builds(string $class): object { return new $class(); }
function picks(Meter $meter, string $method): void { $meter->$method(); }
function lacks(): void { absent(); }
function evaluates(string $code): void { eval($code); }
function keeps(array $tasks): void { foreach ($tasks as $task) { $task(); } }
function invokes(object $task): void { $task->__invoke(); }
function reads(object $meter): int { return $meter->value; }
function fetches(string $class): string { return $class::UNIT; }
function names(string $constant): mixed { return Meter::{$constant}; }

class Job { public function run(): void {} public static function make(): void {} }
final class LateJob extends Job { public function late(): void {} }
function dispatches(Job $job, string $name): void { $job->$name(); }

class Plan { public int $size = 1; protected static int $made = 0; public const KEY = 'plan'; private int $own = 1;
    public function sizes(): int { return $this->size + $this->own; }
    public static function counts(): int { return static::$made + self::$made; }
    public static function keys(): string { return static::KEY . self::KEY; } }
final class BigPlan extends Plan { public int $size = 2; protected static int $made = 5; public const KEY = 'big'; private int $own = 2; }
function plans(Plan $plan): string { return $plan->sizes() . $plan->size . Plan::counts() . Plan::keys(); }

/** @param callable(string): string $by */
function given(string $text, $by = 'App\\measure'): string { return $by($text); }
