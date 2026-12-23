<?php

use Drupal\Component\FileCache\FileCacheFactory;
use Drupal\Core\Database\Database;
use Drupal\Core\DependencyInjection\ContainerBuilder;
use Drupal\Core\DependencyInjection\ServiceProviderInterface;
use Drupal\Core\DrupalKernel;
use Drupal\Core\Extension\Extension;
use Drupal\Core\Language\Language;
use Drupal\Core\Lock\NullLockBackend;
use Drupal\Core\Site\Settings;
use Drupal\node\Entity\Node;
use Drupal\node\Entity\NodeType;
use Drupal\user\Entity\User;
use Symfony\Component\HttpFoundation\Request;

final class InMemory implements ServiceProviderInterface
{
    public function register(ContainerBuilder $container): void
    {
        $container->register('lock', NullLockBackend::class);
        foreach (array_keys($container->findTaggedServiceIds('cache.bin')) as $id) {
            $definition = $container->getDefinition($id);
            $tags = $definition->getTags();
            $tags['cache.bin'][0]['default_backend'] = 'cache.backend.memory';
            $definition->setTags($tags);
        }
        $container->setParameter('language.default_values', Language::$defaultValues);
        $container->setParameter('password.algorithm', PASSWORD_BCRYPT);
        $container->setParameter('password.options', ['cost' => 4]);
    }
}

$modules = ['system', 'user', 'field', 'filter', 'text', 'node', 'sqlite'];
$drupal = "$vendor/drupal";
chdir($drupal);
require_once 'core/includes/bootstrap.inc';
new Settings(['hash_salt' => 'salt', 'file_public_path' => "$work/files", 'twig_cache' => false, 'container_yamls' => [], 'php_storage' => ['default' => ['directory' => $work]]]);
FileCacheFactory::setConfiguration([FileCacheFactory::DISABLE_CACHE => true]);
FileCacheFactory::setPrefix('app');
Database::addConnectionInfo('default', 'default', ['driver' => 'sqlite', 'database' => ':memory:', 'prefix' => '', 'namespace' => 'Drupal\\sqlite\\Driver\\Database\\sqlite', 'autoload' => 'core/modules/sqlite/src/Driver/Database/sqlite/', 'dependencies' => []]);
$loader = require "$vendor/autoload.php";
$loader->addPsr4('Drupal\\sqlite\\', "$drupal/core/modules/sqlite/src");
$GLOBALS['conf']['container_service_providers']['app'] = new InMemory();
$kernel = new DrupalKernel('testing', $loader, false, $drupal);
$kernel->setSitePath('sites/default');
$extensions = [];
foreach ($modules as $name) {
    $extensions[$name] = new Extension($drupal, 'module', "core/modules/$name/$name.info.yml", is_file("core/modules/$name/$name.module") ? "$name.module" : null);
}
$kernel->updateModules($extensions, $extensions);
$kernel->boot();
$kernel->preHandle(Request::create('/'));
Drupal::service('config.storage')->write('core.extension', ['module' => array_fill_keys($modules, 0), 'theme' => []]);
foreach (['user', 'node'] as $type) {
    Drupal::service('entity_type.listener')->onEntityTypeCreate(Drupal::entityTypeManager()->getDefinition($type));
}
$schema = Drupal::database()->schema();
$schema->createTable('node_access', ['fields' => ['nid' => ['type' => 'int', 'not null' => true], 'langcode' => ['type' => 'varchar', 'length' => 12, 'not null' => true], 'fallback' => ['type' => 'int', 'not null' => true], 'gid' => ['type' => 'int', 'not null' => true], 'realm' => ['type' => 'varchar', 'length' => 255, 'not null' => true], 'grant_view' => ['type' => 'int', 'not null' => true], 'grant_update' => ['type' => 'int', 'not null' => true], 'grant_delete' => ['type' => 'int', 'not null' => true]]]);
NodeType::create(['type' => 'page', 'name' => 'Page'])->save();
User::create(['name' => 'ada', 'status' => 1])->save();
Node::create(['type' => 'page', 'title' => 'One', 'uid' => 1, 'status' => 1])->save();
Node::create(['type' => 'page', 'title' => 'Two', 'uid' => 1, 'status' => 0])->save();
