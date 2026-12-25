<?php
namespace CallableTemplates;

class Declared
{
    /** @template T
     * @param callable&T $c
     */
    public function h(callable $c): void
    {
        $c(1);
    }

    /** @template T of callable
     * @param T $c
     */
    public function i(callable $c): void
    {
        $c(1);
    }

    /** @template T
     * @param \Closure&T $c
     */
    public function k($c): void
    {
        $c(1);
    }
}
class Narrowed
{
    /** @template T
     * @param T $c
     */
    public function k($c): void
    {
        if (is_callable($c)) {
            $c(1);
        }
        if ($c instanceof \Closure) {
            $c(1);
        }
    }

    /** @template T
     * @param T|(callable&T) $c
     */
    public function l($c): void
    {
        if (is_callable($c)) {
            $c(1);
        }
    }

    /** @template T
     * @param callable(int): T $c
     */
    public function m($c): void
    {
        $c(1);
    }

    /** @template T
     * @param (callable(int): T)&T $c
     */
    public function n($c): void
    {
        $c(1);
    }

    /** @template T
     * @param (callable&T)|null $c
     */
    public function o($c): void
    {
        if ($c !== null) {
            $c(1);
        }
    }
}
