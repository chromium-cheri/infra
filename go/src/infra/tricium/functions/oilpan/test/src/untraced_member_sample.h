// Sample script for Oilpan/UntracedMember

template <typename T>
class UntracedMember;

class Test {
 public:
  UntracedMember<Test> new_untraced_member;
};
