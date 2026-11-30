#include <stdlib.h>
#include <string.h>
#include <stdio.h>

void f__realloc (char ** v__str1, int* v__len1, char * v__str2, int v__len2) {
  if (*v__len1 != v__len2) {
    char *_tmp_realloc = (char *) realloc(*v__str1, v__len2 * sizeof(char) + 1);
    if (_tmp_realloc == NULL) {       fprintf(stderr, "ERROR OOM: Out of memory, string could not be resized.\n");       exit(1);     }
    *v__str1 = _tmp_realloc;
    *v__len1 = v__len2;
  }
  memcpy(*v__str1, v__str2, v__len2+1);
}

void f_print (char * v__str) {
  printf("%s\n", v__str);
}

void f_put (char * v__str) {
  printf("%s", v__str);
}

void f_greet (char * v_salutation, char * v_name) { // ./test.bk:5
  f_put(v_salutation); // greet:1 // ./test.bk:5
  f_put(" "); // greet:2 // ./test.bk:5
  f_put(v_name); // greet:3 // ./test.bk:5
  f_print("!"); // greet:4 // ./test.bk:5
} // ./test.bk:5
 // ./test.bk:5
void f_hello (char * v_name) { // ./test.bk:9
  f_greet("Hello", v_name); // hello:1 // ./test.bk:9
} // ./test.bk:9
 // ./test.bk:9

int main() {
  f_hello("Alice"); // ./test.bk:12
  f_hello("Bob"); // ./test.bk:13
}
