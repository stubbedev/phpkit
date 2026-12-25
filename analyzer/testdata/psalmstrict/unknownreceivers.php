<?php

namespace UnknownReceivers;

interface Runner { public function run(): void; }

abstract class Missing
{
    private \Nope\Parser $parser;

    public function created(): void { $p = new \Nope\Parser(); $p->parse(); }
    public function assigned(): void { $this->parser = new \Nope\Parser(); $this->parser->parse(); }
    public function declared(\Nope\Parser $p): void { $p->parse(); }
    public function thrown(): void { throw new \Nope\Failure('x'); }
    public function rethrown(mixed $m): void { throw $m; }
    public function returned(): object { return new \Nope\Parser(); }
    public function guarded(): \Nope\Parser
    {
        if (!isset($this->parser)) {
            if (!class_exists(\Nope\Parser::class)) {
                throw new \LogicException('missing');
            }
            $this->parser = new \Nope\Parser();
        }

        return $this->parser;
    }

    /** @return list<\Nope\Limiter> */
    abstract protected function limiters(): array;

    public function joined(): void
    {
        $limiters = $this->limiters();
        if (!$limiters) {
            $limiters = [new \Nope\None()];
        }
        foreach ($limiters as $limiter) {
            $limiter->consume();
        }
    }
}

/** @param class-string|object $target */
function eitherKind($target): void { $target->run(); }
function firstOf(callable $c): void { if (is_array($c)) { $c[0]->run(); } }
function plain(object $o): void { $o->run(); }
function dynamicOn(object $o, bool $b): void { $o->{$b ? 'run' : 'stop'}(); }
/** @param class-string|Runner $target */
function known($target): void { $target->run(); }

function testedClass(string $class): void { if (method_exists($class, 'make')) { $class::make(); } }
/** @param class-string<Runner> $class */
function testedRunner(string $class): void { if (method_exists($class, 'run')) { $class::run(); } }

class Dynamic
{
    private static array $first = [];
    private mixed $value = null;

    public function narrowed(string $name): void { if ($this->$name instanceof Runner) { $this->$name->run(); } }
    public function held(): void { if ($this->value instanceof Runner) { $this->value->run(); } }
    public static function item(string $name, string $key): void { if (isset(self::${$name}[$key]['a'])) { echo strlen(self::${$name}[$key]['a']); } }
    public function defaulted(mixed $m): void { $m->all()['a'] ?? 1; }
    public function read(mixed $m): void { $m->all()['a']; }
    public function onString(string $class): void { $class::all()['a']; }
}
