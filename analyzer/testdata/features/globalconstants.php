<?php
namespace Features\GlobalConstants;
#[\Attribute]
class A {}
#[\Attribute(\Attribute::TARGET_CONSTANT)]
class Both { public function __construct(public int $a) {} }
#[A]
const ONE = 1;
#[Missing]
const TWO = 1;
#[Both(1)]
const THREE = 1;
#[Both('a')]
const FOUR = 1;
#[Both(1), Both(2)]
const FIVE = 1;
#[Both]
const SIX = 1;
#[\Override]
const SEVEN = 1;
#[\Deprecated]
const EIGHT = 1;
#[GlobConst]
const ELEVEN = 1;
#[\stdClass]
const TWELVE = 1;
