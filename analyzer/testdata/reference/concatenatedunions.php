<?php

namespace Reference\ConcatenatedUnions;

final class Plain {}
class Open {}
interface Face {}
final class Text { public function __toString(): string { return 'a'; } }
enum Suit: string { case A = 'a'; }
/**
 * @template T
 * @template TO of object
 * @template TS of Plain|string
 */
final class Concatenated {
    /**
     * @param T|string $t
     * @param TO|string $to
     * @param TS $ts
     * @param array<int>|string $arr
     * @param callable|string $call
     * @param callable-string|\Closure $cs
     * @param iterable<int>|string $it
     * @param array<Plain|string> $list
     */
    public function each(
        Plain|string $a, Open|string $b, Face|string $c, Text|string $d, Suit|string $e, object|string $o,
        Plain|Text $pt, Plain|null $pn, Plain|int $pi, string|\Stringable $s, $t, $to, $ts, $arr, $call, $cs,
        $it, $list, Plain $p, Plain|Open $po, \DateTimeInterface|string $dt, self|string $self,
    ): void {
        echo 'a' . $a;
        echo 'a' . $b;
        echo 'a' . $c;
        echo 'a' . $d;
        echo 'a' . $e;
        echo 'a' . $o;
        echo 'a' . $pt;
        echo 'a' . $pn;
        echo 'a' . $pi;
        echo 'a' . $s;
        echo 'a' . $t;
        echo 'a' . $to;
        echo 'a' . $ts;
        echo 'a' . $arr;
        echo 'a' . $call;
        echo 'a' . $cs;
        echo 'a' . $it;
        echo 'a' . $list[0];
        echo 'a' . $p;
        echo 'a' . $po;
        echo 'a' . $dt;
        echo 'a' . $self;
        echo $a . 'a';
        $a .= 'x';
        $z = 'x';
        $z .= $b;
        echo $z;
        echo "a$b";
        echo $b;
        echo 'a' . (\method_exists($o, '__toString') ? $o : 'b');
        if (is_scalar($o) || $o instanceof \Stringable) { echo 'a' . $o; }
    }
}

final class LinkFormat
{
    private string|\Closure|null $format = null;

    private function made(): string|\Closure|null
    {
        return rand() ? 'a' : (rand() ? strlen(...) : null);
    }

    public function prefixed(string $host): string
    {
        if ($this->format && (!$this->format instanceof \Closure || $this->format = $this->made())) {
            return $host . $this->format;
        }

        return $host;
    }

    public function told(string $host): string
    {
        $this->format = $this->made();
        if ($this->format instanceof \Closure) {
            return $host;
        }

        return $host . $this->format;
    }
}
