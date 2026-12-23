<?php

use Magento\Framework\Api\Code\Generator\ExtensionAttributesGenerator;
use Magento\Framework\Api\Code\Generator\ExtensionAttributesInterfaceGenerator;
use Magento\Framework\Api\Code\Generator\SearchResults;
use Magento\Framework\Api\ExtensionAttribute\Config as ExtensionConfig;
use Magento\Framework\Api\ExtensionAttribute\Config\Converter;
use Magento\Framework\App\ObjectManager;
use Magento\Framework\Code\Generator;
use Magento\Framework\Code\Generator\Autoloader;
use Magento\Framework\Code\Generator\Io;
use Magento\Framework\Filesystem\Driver\File;
use Magento\Framework\Interception\Code\Generator\Interceptor;
use Magento\Framework\Interception\PluginListInterface;
use Magento\Framework\ObjectManager\Code\Generator\Factory;
use Magento\Framework\ObjectManager\Code\Generator\Proxy;
use Magento\Framework\ObjectManager\Config\Config;
use Magento\Framework\ObjectManager\ConfigInterface;
use Magento\Framework\ObjectManager\Factory\Dynamic\Developer;
use Magento\Framework\ObjectManager\FactoryInterface;

final class DeclaredExtensions extends ExtensionConfig
{
    public function __construct(private array $attributes)
    {
    }

    public function get($path = null, $default = null)
    {
        return $path === null ? $this->attributes : $this->attributes[$path] ?? $default;
    }
}

final class NoPlugins implements PluginListInterface
{
    public function getNext($type, $method, $code = null)
    {
        return null;
    }

    public function getPlugin($type, $code)
    {
        return null;
    }
}

$document = static function (string $path): DOMDocument {
    $xml = new DOMDocument();
    $xml->load($path);

    return $xml;
};
$preferences = [];
foreach (["$root/app/etc/di.xml", "$root/app/code/App/Shop/etc/di.xml"] as $path) {
    foreach ($document($path)->getElementsByTagName('preference') as $preference) {
        $preferences[$preference->getAttribute('for')] = $preference->getAttribute('type');
    }
}
$config = new Config();
$config->extend(['preferences' => $preferences]);
$factory = new Developer($config);
$shared = [
    ConfigInterface::class => $config,
    FactoryInterface::class => $factory,
    PluginListInterface::class => new NoPlugins(),
    ExtensionConfig::class => new DeclaredExtensions((new Converter())->convert($document("$root/app/code/App/Shop/etc/extension_attributes.xml"))),
];
$manager = new ObjectManager($factory, $config, $shared);
$shared[ObjectManager::class] = $manager;
$factory->setObjectManager($manager);
ObjectManager::setInstance($manager);
$generator = new Generator(new Io(new File(), "$work/generated"), [
    Factory::ENTITY_TYPE => Factory::class,
    Proxy::ENTITY_TYPE => Proxy::class,
    Interceptor::ENTITY_TYPE => Interceptor::class,
    ExtensionAttributesInterfaceGenerator::ENTITY_TYPE => ExtensionAttributesInterfaceGenerator::class,
    ExtensionAttributesGenerator::ENTITY_TYPE => ExtensionAttributesGenerator::class,
    SearchResults::ENTITY_TYPE => SearchResults::class,
]);
$generator->setObjectManager($manager);
spl_autoload_register([new Autoloader($generator), 'load']);
