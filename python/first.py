# #print even numbers
# for i in range(0,100,1):
#     if(i%2==0):
#         print(i)

# print("---------")
# for i in range(0,100,2):
#     print(i)

# for i in range(0,100,1):
#     if(i%3==0):
#         print(i)

# for i in range(0,100,1):
#     if(i%3!=0):
#         print(i)

values=[89,87,84]
pods=["pod1","pod2","pod3"]
threshold=85
for i,j in zip(pods,values):
    if(j>threshold):
        print(i+" 00M killed")

