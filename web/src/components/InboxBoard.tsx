import { useEffect, useState } from 'react';
import { Card, Text, Badge, ActionIcon, Group, ScrollArea, Button, Menu, LoadingOverlay, Collapse } from '@mantine/core';
import { IconCategory, IconRefresh, IconChevronDown, IconChevronUp } from '@tabler/icons-react';
import { useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import type { InboxItem } from '../types';
import { inboxApi } from '../api/client';
import { getTelegramUserId } from '../utils/telegram';

interface ItemCardProps {
  item: InboxItem;
  onCategoryChange: (itemId: string, newCategory: string) => void;
}

function ItemCard({ item, onCategoryChange }: ItemCardProps) {
  const categories = ['inbox', 'health', 'meeting', 'shopping', 'important'];
  const categoryColors: Record<string, string> = {
    inbox: 'gray',
    health: 'red',
    meeting: 'blue',
    shopping: 'green',
    important: 'orange',
  };

  const categoryNames: Record<string, string> = {
    inbox: 'Inbox',
    health: 'Здоровье',
    meeting: 'Встречи',
    shopping: 'Покупки',
    important: 'Важно',
  };

  return (
    <Card shadow="sm" padding="sm" radius="md" withBorder mb="xs" style={{ cursor: 'pointer' }}>
      <Text size="xs" c="dimmed" mb="xs">
        {new Date(item.created_at).toLocaleString('ru-RU', {
          day: '2-digit',
          month: '2-digit',
          hour: '2-digit',
          minute: '2-digit',
        })}
      </Text>
      <Text size="sm" mb="xs" style={{ wordBreak: 'break-word' }}>
        {item.text}
      </Text>
      <Group justify="space-between" align="center" wrap="nowrap">
        <Badge color={categoryColors[item.category] || 'gray'} variant="light" size="sm">
          {categoryNames[item.category] || item.category}
        </Badge>
        <Menu shadow="md" width={200}>
          <Menu.Target>
            <ActionIcon variant="subtle" color="blue" size="sm">
              <IconCategory size={16} />
            </ActionIcon>
          </Menu.Target>
          <Menu.Dropdown>
            <Menu.Label>Изменить категорию</Menu.Label>
            {categories.map((category) => (
              <Menu.Item
                key={category}
                onClick={() => onCategoryChange(item.id, category)}
                disabled={item.category === category}
              >
                {categoryNames[category]}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
      </Group>
    </Card>
  );
}

interface ColumnProps {
  title: string;
  items: InboxItem[];
  onCategoryChange: (itemId: string, newCategory: string) => void;
  color?: string;
  category: string;
  isExpanded: boolean;
  onToggle: () => void;
}

function Column({ title, items, onCategoryChange, color = 'blue', isMobile, category, isExpanded, onToggle }: ColumnProps & { isMobile: boolean }) {
  const isEmpty = items.length === 0;

  return (
    <div style={{ minWidth: isMobile ? '100%' : '280px', maxWidth: '100%', flex: '1 1 auto', width: '100%' }}>
      <Card shadow="sm" padding="md" radius="md" withBorder style={{ height: isMobile ? 'auto' : '100%', display: 'flex', flexDirection: 'column' }}>
        <Group mb="md" wrap="nowrap" style={{ cursor: category === 'inbox' ? 'default' : 'pointer' }} onClick={category === 'inbox' ? undefined : onToggle}>
          <Badge color={color} size="lg" variant="light">
            {title}
          </Badge>
          <Badge variant="light" color="gray">
            {items.length}
          </Badge>
          {category !== 'inbox' && (
            <ActionIcon
              variant="subtle"
              color="gray"
              size="sm"
              style={{ marginLeft: 'auto' }}
              onClick={(e) => {
                e.stopPropagation();
                onToggle();
              }}
            >
              {isExpanded ? <IconChevronUp size={16} /> : <IconChevronDown size={16} />}
            </ActionIcon>
          )}
        </Group>
        <Collapse in={isExpanded}>
          <ScrollArea style={{ flex: 1, minHeight: isMobile ? '400px' : 'calc(100vh - 200px)' }} type="auto">
            {isEmpty ? (
              <Text c="dimmed" size="sm" ta="center" py="xl">
                Пусто
              </Text>
            ) : (
              items.map((item) => (
                <ItemCard key={item.id} item={item} onCategoryChange={onCategoryChange} />
              ))
            )}
          </ScrollArea>
        </Collapse>
      </Card>
    </div>
  );
}

export function InboxBoard() {
  const [items, setItems] = useState<InboxItem[]>([]);
  const [loading, setLoading] = useState(true);
  const isMobile = useMediaQuery('(max-width: 768px)');
  const [expandedCategories, setExpandedCategories] = useState<Set<string>>(new Set(['inbox']));

  const toggleCategory = (category: string) => {
    // Inbox всегда должен быть открыт
    if (category === 'inbox') {
      return;
    }
    setExpandedCategories((prev) => {
      const next = new Set(prev);
      if (next.has(category)) {
        next.delete(category);
      } else {
        next.add(category);
      }
      return next;
    });
  };

  const loadItems = async () => {
    try {
      setLoading(true);
      const userId = getTelegramUserId();
      
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен. Убедитесь, что вы открыли приложение через Telegram Web App.',
          color: 'red',
        });
        return;
      }
      const data = await inboxApi.listItems(userId, 100);
      setItems(data);
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Не удалось загрузить события';
      
      notifications.show({
        title: 'Ошибка загрузки',
        message: errorMessage,
        color: 'red',
      });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadItems();
  }, []);

  const handleCategoryChange = async (itemId: string, newCategory: string) => {
    try {
      const userId = getTelegramUserId();
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен',
          color: 'red',
        });
        return;
      }
      await inboxApi.updateCategory(itemId, newCategory, userId);
      await loadItems();
      notifications.show({
        title: 'Успешно',
        message: 'Категория изменена',
        color: 'green',
      });
    } catch (err) {
      notifications.show({
        title: 'Ошибка',
        message: err instanceof Error ? err.message : 'Не удалось изменить категорию',
        color: 'red',
      });
    }
  };

  const categoryColors: Record<string, string> = {
    inbox: 'gray',
    health: 'red',
    meeting: 'blue',
    shopping: 'green',
    important: 'orange',
  };

  const categories = ['inbox', 'health', 'meeting', 'shopping', 'important'];
  const categoryNames: Record<string, string> = {
    inbox: 'Inbox',
    health: 'Здоровье',
    meeting: 'Встречи',
    shopping: 'Покупки',
    important: 'Важно',
  };

  const itemsByCategory = categories.reduce((acc, category) => {
    acc[category] = items.filter((item) => item.category === category);
    return acc;
  }, {} as Record<string, InboxItem[]>);

  return (
    <div style={{ position: 'relative', height: '100vh', overflow: 'hidden' }}>
      <LoadingOverlay visible={loading} />

      <div
        style={{
          display: 'flex',
          gap: '12px',
          padding: '12px',
          height: '100%',
          overflowX: isMobile ? 'hidden' : 'auto',
          overflowY: isMobile ? 'auto' : 'hidden',
          backgroundColor: 'var(--mantine-color-dark-8)',
          flexDirection: isMobile ? 'column' : 'row',
        }}
      >
        {categories.map((category) => (
          <Column
            key={category}
            category={category}
            title={categoryNames[category]}
            items={itemsByCategory[category] || []}
            onCategoryChange={handleCategoryChange}
            color={categoryColors[category]}
            isMobile={isMobile}
            isExpanded={expandedCategories.has(category)}
            onToggle={() => toggleCategory(category)}
          />
        ))}
      </div>
      
      <Group gap="xs" style={{ position: 'fixed', bottom: '20px', right: '20px', zIndex: 1000 }}>
        <Button
          onClick={loadItems}
          leftSection={<IconRefresh size={16} />}
          loading={loading}
        >
          Обновить
        </Button>
      </Group>
    </div>
  );
}

