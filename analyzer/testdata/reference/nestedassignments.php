<?php

namespace NestedAssignments;

class Request
{
    public function main(): ?Request { return null; }
    public function base(): string { return ''; }
}

/** @template T
 * @param T $x
 * @return T|int */
function same(mixed $x): mixed { return $x; }

class Format
{
    public function __construct(private string|\Closure|null $format = null, private ?Request $request = null) {}

    public function link(): ?string
    {
        if ($this->request && $this->format) {
            $request = $this->request->main();
            if ($request instanceof Request && (!$this->format instanceof \Closure || $this->format = strtoupper('a' . ($this->format)()))) {
                return $request->base() . $this->format;
            }
            return $this->format;
        }
        return null;
    }

    public function variable(?Request $request, string|\Closure|null $format): ?string
    {
        if ($format && (!$format instanceof \Closure || $format = strtoupper('a' . $format()))) {
            return $format;
        }
        if ($request && ($format = same($format))) {
            return $format;
        }
        return $format;
    }
}
