CC = g++
CFLAGS = --std=c++17 -Wall -pedantic -Werror -g -Wno-unused-variable
DEPS = 
OBJECTS = 
PROGRAM = client

.PHONY: all clean lint

all: $(PROGRAM)

%.o: %.cpp $(DEPS)
	$(CC) $(CFLAGS) -c $<

client: client.o $(OBJECTS)
	$(CC) $(CFLAGS) -o $@ $^ -lws2_32

clean:
	rm *.o $(PROGRAM)