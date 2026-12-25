<?php

return [
	'fills' => ['bool', '&w_array' => 'array'],
	'gets' => ['mixed', 'key' => 'string'],
	'gets\'1' => ['array', 'keys' => 'string[]'],
	'gets\'2' => ['array', 'keys' => 'int'],
	'mapped' => ['void', 'value' => 'mixed'],
	'opens' => ['bool', 'handle' => 'resource'],
	'opens\'1' => ['bool', 'handle' => 'string'],
	'puts' => ['bool', 'key' => 'string', 'value' => 'mixed'],
	'puts\'1' => ['array', 'values' => 'array', 'unused' => 'mixed'],
	'sets' => ['bool', 'key' => 'string', 'value' => 'mixed'],
	'sets\'1' => ['array', 'values' => 'array', 'unused' => 'mixed'],
	'sorts' => ['bool', '&rw_array' => 'array'],
	'unlisted' => ['void', 'value' => 'mixed'],
];
