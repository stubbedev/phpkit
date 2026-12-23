<?php

$traverser = new \PhpParser\NodeTraverser();

return $traverser->traverse([null]) === [null];
