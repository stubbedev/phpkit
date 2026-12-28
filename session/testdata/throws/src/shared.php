<?php

namespace Shared;

function checks(int $n): int { if ($n > 5) { throw new \OutOfRangeException('n'); } return $n; }
