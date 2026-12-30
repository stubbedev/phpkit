<?php

namespace Mockery {
    interface LegacyMockInterface { public function shouldReceive(...$names); public function shouldHaveReceived($name = null); }
    interface MockInterface extends LegacyMockInterface { public function allows($something = []); public function expects($something = null); }
}

namespace {
    class Mockery { public static function mock(...$args): \Mockery\MockInterface { throw new \Exception(); } public static function spy(...$args): \Mockery\MockInterface { throw new \Exception(); } }
}
