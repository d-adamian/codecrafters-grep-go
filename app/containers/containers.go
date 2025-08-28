package containers

type Stack[T any] struct {
	Items []T
}

func (s *Stack[T]) Push(item T) {
	s.Items = append(s.Items, item)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.Items) == 0
}

func (s *Stack[T]) Pop() T {
	item := s.Items[len(s.Items)-1]
	s.Items = s.Items[:len(s.Items)-1]
	return item
}

func (s *Stack[T]) Copy() *Stack[T] {
	stackCopy := Stack[T]{}
	copy(s.Items, stackCopy.Items)
	return &stackCopy
}

type Deque[T any] struct {
	Items []*T
}

func (d *Deque[T]) PushFront(item *T) {
	d.Items = append([]*T{item}, d.Items...)
}

func (d *Deque[T]) IsEmpty() bool {
	return len(d.Items) == 0
}

func (d *Deque[T]) PopFront() *T {
	if d.IsEmpty() {
		return nil
	}
	item := d.Items[0]
	d.Items = d.Items[1:]
	return item
}

func (d *Deque[T]) PushBack(item *T) {
	d.Items = append(d.Items, item)
}
