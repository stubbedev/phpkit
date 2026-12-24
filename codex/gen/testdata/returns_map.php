<?php

return [
	'counted' => ['0|positive-int|false', 'text'=>'string'],
	'described' => ['0|positive-int|false|null', 'text'=>'string'],
	'mappedonly' => ['positive-int', 'text'=>'string'],
	'declaredhere' => ['array<string,string>'],
	'overloaded' => ['non-empty-string', 'value'=>'int'],
	'overloaded\'1' => ['non-empty-string', 'value'=>'string'],
	'overloadedonly' => ['non-empty-string', 'value'=>'int'],
	'overloadedonly\'1' => ['non-empty-string', 'value'=>'string'],
	'converted' => ['int|float', 'value'=>'mixed'],
	'Stubbed::size' => ['positive-int'],
	'Stubbed::length' => ['positive-int'],
	'Named\Node::next' => ['static'],
];
