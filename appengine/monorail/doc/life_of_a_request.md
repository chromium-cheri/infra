1) Code walkthrough of issueentry page; start with the page url itself.

2) How is this looked up? Look at monorailapp.py; the routes are set up by the
registerpages method in monorailapp.py This method uses the Route that webapp2
provides. This comes from issueentry.py; and that class inherits from
servlet.Servlet, which is the base of them all.  Then, when a request comes in,
it's dispatched by the overridden dispatch method of servlet.Servlet; this also
constructs the self.mr object that's quite widely referenced elsewhere later.

guess: servlet.Servlet also calls the stuff to gather page data, or process
form data, calls ezt on the page template that's defined in inherited classes
with the gathered data, and renders the final result.
