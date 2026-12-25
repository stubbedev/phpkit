<?php

$write = (new ReflectionFunction('stream_select'))->getParameters()[1];

return $write->getName() === 'write' && (string) $write->getType() === '?array';
