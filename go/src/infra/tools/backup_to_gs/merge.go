package main

func mergeFileInfoChans(c1 <-chan fileInfo, c2 <-chan fileInfo) <-chan fileInfo {
	merged := make(chan fileInfo, 10)

	go func() {
		for i := 2; i > 0; {
			select {
			case f1, ok := <-c1:
				if !ok {
					c1 = nil
					i--
					continue
				}
				merged <- f1
			case f2, ok := <-c2:
				if !ok {
					c2 = nil
					i--
					continue
				}
				merged <- f2
			}
		}
		close(merged)
	}()

	return merged
}
