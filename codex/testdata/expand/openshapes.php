<?php

namespace E;

/**
 * @phpstan-type Known array{a: int, b?: string}
 * @phpstan-type Rest array<string, mixed>
 */
class OpenShapes
{
    /** @return array{a: int}&array<string, mixed> */
    public function opened() {}

    /** @return array<string, mixed>&array{a: int} */
    public function swapped() {}

    /** @return Known&Rest */
    public function aliased() {}

    /** @return array{a: mixed}&array<string, int> */
    public function narrowed() {}

    /** @return array{a?: int}&non-empty-array<string, int> */
    public function filled() {}

    /** @return array{a: int}&array{b: int}&array<string, int> */
    public function joined() {}

    /** @return array{0: int}&array<string, mixed> */
    public function impossible() {}

    /** @return array{a: int}&array{b: int} */
    public function sealed() {}

    /** @return Known&\Countable */
    public function object() {}

    /** @return Known&Known */
    public function same() {}
}
